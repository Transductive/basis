package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func digest(data []byte) string { return fmt.Sprintf("sha256:%x", sha256.Sum256(data)) }

// The Docker index includes provenance timestamps. Compare runtime configuration
// and ordered uncompressed layer IDs instead of treating a new index as a change.
func (img image) fingerprint() string {
	return digest([]byte(img.OS + "/" + img.Architecture + "\n" + strings.Join(img.RootFS.Layers, "\n") + "\n" + string(img.Config)))
}

type buildState struct {
	Inputs, Content string
	Refreshed       time.Time
}

func (r release) inputs() (string, error) {
	h := sha256.New()
	fmt.Fprintln(h, r.plan, os.Getenv("DOCKER_DEFAULT_PLATFORM"), os.Getenv("BUILDX_BUILDER"))
	manifest := filepath.Join(filepath.Dir(r.dockerfile), "wolfi.packages")
	for _, path := range []string{r.dockerfile, manifest, ".dockerignore", "containers/basis-java.sh"} {
		data, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		fmt.Fprintf(h, "%s %s\n", path, digest(data))
	}
	return fmt.Sprintf("%x", h.Sum(nil)), nil
}

func build(rs []release, force bool) error {
	if err := os.MkdirAll("dist/build", 0755); err != nil {
		return err
	}
	var cached, fresh []string
	states := map[string]buildState{}
	for _, r := range rs {
		inputs, err := r.inputs()
		if err != nil {
			return err
		}
		var prev buildState
		data, _ := os.ReadFile("dist/build/" + r.key() + ".json")
		_ = json.Unmarshal(data, &prev)
		local, lookup := r.localImage()
		stale := time.Since(prev.Refreshed) >= 24*time.Hour
		if !force && !stale && prev.Inputs == inputs && lookup == nil && prev.Content == local.fingerprint() {
			fmt.Println("Unchanged", r.image)
			continue
		}
		if force || (stale && (prev.Content != "" || lookup != nil || time.Since(local.Created) >= 24*time.Hour)) {
			fresh = append(fresh, r.target)
		} else {
			cached = append(cached, r.target)
		}
		states[r.key()] = buildState{Inputs: inputs, Refreshed: time.Now().UTC()}
	}
	for i, targets := range [][]string{cached, fresh} {
		if len(targets) == 0 {
			continue
		}
		args := []string{"buildx", "bake", "--jobs", "3", "--load"}
		if i == 1 {
			args = append(args, "--no-cache")
		}
		if err := run(os.Stdout, "docker", append(args, targets...)...); err != nil {
			return err
		}
	}
	for _, r := range rs {
		state, changed := states[r.key()]
		if !changed {
			continue
		}
		local, err := r.localImage()
		if err != nil {
			return err
		}
		state.Content = local.fingerprint()
		data, err := json.Marshal(state)
		if err != nil {
			return err
		}
		if err := os.WriteFile("dist/build/"+r.key()+".json", data, 0644); err != nil {
			return err
		}
	}
	return nil
}
