// Command basis runs the host-side tasks defined in mise.toml.
package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

func main() {
	log.SetFlags(0)
	// The hourly check only needs the pinned bases, not a Bake release selection.
	if len(os.Args) == 2 && (os.Args[1] == "fingerprint" || os.Args[1] == "refresh") {
		if err := checkRefresh(os.Args[1]); err != nil {
			log.Fatal(err)
		}
		return
	}
	tasks := map[string]func([]release) error{
		"smoke":     func(rs []release) error { return testSuite("smoke", rs) },
		"cluster":   func(rs []release) error { return testSuite("cluster", rs) },
		"scan":      scan,
		"verify":    verify,
		"export":    export,
		"snapshot":  snapshot,
		"bundle":    func(rs []release) error { return collect(rs, true) },
		"assemble":  func(rs []release) error { return assemble(rs, false) },
		"published": func(rs []release) error { return assemble(rs, true) },
		"audit":     audit,
		"build":     func(rs []release) error { return build(rs, false) },
		"rebuild":   func(rs []release) error { return build(rs, true) },
	}
	if len(os.Args) != 2 || tasks[os.Args[1]] == nil {
		log.Fatal("usage: basis fingerprint|refresh|build|rebuild|smoke|cluster|scan|audit|verify|export|snapshot|bundle|assemble|published")
	}
	plan, err := output("docker", "buildx", "bake", "--print")
	if err != nil {
		log.Fatal(err)
	}
	releases, err := parsePlan(plan)
	if err != nil {
		log.Fatal(err)
	}
	if err := tasks[os.Args[1]](releases); err != nil {
		log.Fatal(err)
	}
}

type release struct {
	target, version, upstream, image, alias string
	engine, repository, dockerfile          string
	plan                                    string
}

func (r release) key() string { return r.engine + "-" + r.version }

func parsePlan(data string) ([]release, error) {
	var plan struct {
		Target map[string]json.RawMessage
	}
	if err := json.Unmarshal([]byte(data), &plan); err != nil {
		return nil, err
	}
	if len(plan.Target) == 0 {
		return nil, fmt.Errorf("Bake selected no releases")
	}
	var releases []release
	valid := regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$")
	seen := map[string]bool{}
	for _, name := range slices.Sorted(maps.Keys(plan.Target)) {
		var t struct {
			Args       map[string]string
			Tags       []string
			Dockerfile string
		}
		if err := json.Unmarshal(plan.Target[name], &t); err != nil {
			return nil, err
		}
		engine, _, _ := strings.Cut(name, "-")
		repo := map[string]string{"flink": "flink-jvm", "spark": "spark-jvm-python3"}[engine]
		prefix := strings.ToUpper(engine)
		v, up := t.Args[prefix+"_VERSION"], t.Args[prefix+"_IMAGE"]
		if repo == "" || !valid.MatchString(v) || seen[engine+v] || up == "" {
			return nil, fmt.Errorf("invalid or duplicate Bake target %q", name)
		}
		tag := "basis/" + repo + ":" + v
		if len(t.Tags) != 2 || !slices.Contains(t.Tags, tag) || !slices.Contains(t.Tags, tag+"-wolfi") {
			return nil, fmt.Errorf("expected %s and %s-wolfi, got %v", tag, tag, t.Tags)
		}
		seen[engine+v] = true
		releases = append(releases, release{name, v, up, tag, tag + "-wolfi", engine, repo, t.Dockerfile, string(plan.Target[name])})
	}
	return releases, nil
}

func output(name string, args ...string) (string, error) {
	data, err := exec.Command(name, args...).Output()
	if e, ok := err.(*exec.ExitError); ok {
		return "", fmt.Errorf("%s %s: %w: %s", name, args[0], err, e.Stderr)
	}
	return strings.TrimSpace(string(data)), err
}

func run(w io.Writer, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Stdout, cmd.Stderr = w, w
	return cmd.Run()
}

type image struct {
	ID, OS, Architecture string
	Size                 int64
	Created              time.Time
	RootFS               struct{ Layers []string }
	Config               json.RawMessage
}

func (r release) localImage() (image, error) {
	local, err := inspect(r.image)
	if err != nil {
		return image{}, err
	}
	alias, err := inspect(r.alias)
	if err != nil {
		return image{}, err
	}
	if local.ID != alias.ID {
		return image{}, fmt.Errorf("%s and %s point to different images", r.image, r.alias)
	}
	return local, nil
}

func inspect(ref string) (image, error) {
	data, err := output("docker", "image", "inspect", "--format", "{{json .}}", ref)
	if err != nil {
		return image{}, err
	}
	var img image
	if err := json.Unmarshal([]byte(data), &img); err != nil {
		return image{}, err
	}
	if img.ID == "" || img.Size <= 0 || img.OS == "" || img.Architecture == "" {
		return image{}, fmt.Errorf("incomplete image metadata for %s", ref)
	}
	return img, nil
}

func exportArgs(rs []release) []string {
	args := []string{"buildx", "bake", "--jobs", "3"}
	for _, r := range rs {
		args = append(args, "--set", r.target+".output=type=oci,dest=dist/"+r.repository+"-"+r.version+"-wolfi.tar")
	}
	return args
}

func export(rs []release) error {
	if err := os.MkdirAll("dist", 0755); err != nil {
		return err
	}
	return run(os.Stdout, "docker", exportArgs(rs)...)
}

func writeCSV(path string, rows [][]string) error {
	var buf strings.Builder
	if err := csv.NewWriter(&buf).WriteAll(rows); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(buf.String()), 0644)
}

// Remote builders may have the source only in the build cache.
func (r release) upstreamImage(platform string) (image, error) {
	if img, err := inspect(r.upstream); err == nil {
		return img, nil
	}
	if err := run(os.Stderr, "docker", "pull", "--quiet", "--platform", platform, r.upstream); err != nil {
		return image{}, err
	}
	return inspect(r.upstream)
}
