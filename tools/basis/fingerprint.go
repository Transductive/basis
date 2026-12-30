package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Only the pinned FROM reference comes from the Dockerfile. Package requests
// live in the same files BuildKit mounts for apk add.
var wolfiFrom = regexp.MustCompile(`(?m)^FROM[ \t]+(cgr\.dev/chainguard/wolfi-base@sha256:[0-9a-f]{64})(?:[ \t]+AS[ \t]+\w+)?\s*$`)
var packageName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9+._-]*$`)

func packageRequests(dir string) ([]string, error) {
	files := []string{"wolfi.packages"}
	if filepath.Base(dir) == "devx" {
		files = append(files, "wolfi.ops.packages")
	}
	var requests []string
	for _, file := range files {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		names := strings.Fields(string(data))
		if len(names) == 0 {
			return nil, fmt.Errorf("%s: empty package list", path)
		}
		for _, name := range names {
			if !packageName.MatchString(name) {
				return nil, fmt.Errorf("%s: invalid package name %q", path, name)
			}
		}
		requests = append(requests, names...)
	}
	return requests, nil
}

func simulatePackages(ctx context.Context, base string, requests []string) (string, error) {
	args := []string{"run", "--rm", "--platform", "linux/amd64", base, "sh", "-ec",
		`apk update >/dev/null
apk upgrade --simulate
apk add --simulate --upgrade "$@"`, "sh"}
	out, err := exec.CommandContext(ctx, "docker", append(args, requests...)...).Output()
	if e, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("apk simulation: %w: %s", err, e.Stderr)
	}
	return string(out), err
}

type resolver func(context.Context, string, []string) (string, error)

func packageFingerprint(ctx context.Context, resolve resolver) (string, error) {
	files, err := filepath.Glob("containers/*/wolfi.Dockerfile")
	if err != nil || len(files) == 0 {
		return "", fmt.Errorf("no Wolfi Dockerfiles found")
	}
	var plans strings.Builder
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return "", err
		}
		matches := wolfiFrom.FindAllSubmatch(data, -1)
		if len(matches) != 1 {
			return "", fmt.Errorf("%s: expected one pinned Wolfi base", file)
		}
		base := string(matches[0][1])
		requests, err := packageRequests(filepath.Dir(file))
		if err != nil {
			return "", err
		}
		result, err := resolve(ctx, base, requests)
		if err != nil {
			return "", fmt.Errorf("%s: %w", file, err)
		}
		if strings.TrimSpace(result) == "" {
			return "", fmt.Errorf("%s: empty apk plan", file)
		}
		lines := strings.Split(strings.TrimSpace(result), "\n")
		slices.Sort(lines)
		fmt.Fprintln(&plans, filepath.ToSlash(file), base, strings.Join(requests, " "), digest([]byte(strings.Join(lines, "\n"))))
	}
	return digest([]byte(plans.String())), nil
}
