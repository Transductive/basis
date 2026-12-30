package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRefreshDecision(t *testing.T) {
	now := time.Date(2026, 12, 30, 4, 0, 0, 0, time.UTC)
	current := releaseInputs{"commit", "packages", now}
	for _, tc := range []struct {
		event    string
		previous releaseInputs
		reason   string
	}{
		{"schedule", current, "unchanged"},
		{"", current, "unchanged"},
		{"push", current, "push"},
		{"workflow_dispatch", current, "workflow_dispatch"},
		{"schedule", releaseInputs{}, "no valid publication"},
		{"schedule", releaseInputs{"commit", "packages", now.Add(time.Minute)}, "no valid publication"},
		{"schedule", releaseInputs{"commit", "packages", now.Add(-time.Second)}, "daily scan"},
		{"schedule", releaseInputs{"other", "packages", now}, "commit changed"},
		{"schedule", releaseInputs{"commit", "changed", now}, "Wolfi packages changed"},
	} {
		got := decideRefresh(current, tc.previous, tc.event)
		if got.Reason != tc.reason || got.Rebuild != (tc.reason != "unchanged") {
			t.Errorf("%+v: got %+v", tc, got)
		}
	}
	current.Packages = ""
	if !decideRefresh(current, current, "schedule").Rebuild {
		t.Fatal("failed probe suppressed a build")
	}
}

func TestPublishedInputs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/basis/build-inputs.json":
			fmt.Fprint(w, `{"commit":"sha","packages":"hash","checkedAt":"2026-12-30T13:00:00Z","lastBuilt":"2026-12-30T13:15:00Z"}`)
		case "/broken/build-inputs.json":
			fmt.Fprint(w, "not JSON")
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	got, err := publishedInputs(srv.URL + "/basis/")
	if err != nil || got.Commit != "sha" || got.Packages != "hash" || got.CheckedAt.IsZero() {
		t.Fatalf("publication: %+v, %v", got, err)
	}
	for _, path := range []string{"/broken", "/missing"} {
		if _, err := publishedInputs(srv.URL + path); err == nil {
			t.Errorf("accepted %s", path)
		}
	}
}

func TestWolfiInputs(t *testing.T) {
	t.Chdir(t.TempDir())
	write := func(name, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	const dir = "containers/devx/"
	const dockerfile = dir + "wolfi.Dockerfile"
	base := "cgr.dev/chainguard/wolfi-base@sha256:" + strings.Repeat("a", 64)
	write(dockerfile, "FROM "+base+" AS dev\nFROM dev AS ops\n")
	write(dir+"wolfi.packages", "bash\nlibstdc++\n")
	write(dir+"wolfi.ops.packages", "docker-cli\n")
	write("containers/basis-java.sh", "")
	write(".dockerignore", "")
	r := release{dockerfile: dockerfile}
	local, err := r.inputs()
	if err != nil {
		t.Fatal(err)
	}
	result := "bash 1\ndocker-cli 2"
	resolve := func(_ context.Context, image string, pkgs []string) (string, error) {
		if image != base || !slices.Equal(pkgs, []string{"bash", "libstdc++", "docker-cli"}) {
			t.Fatalf("unexpected request %q %v", image, pkgs)
		}
		return result, nil
	}
	hash := func() string {
		t.Helper()
		got, err := packageFingerprint(t.Context(), resolve)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	first := hash()
	result = "docker-cli 2\nbash 1"
	if first != hash() {
		t.Fatal("output order changed hash")
	}
	result = "docker-cli 3\nbash 1"
	if first == hash() {
		t.Fatal("package change missed")
	}
	failed := func(context.Context, string, []string) (string, error) { return "", errors.New("offline") }
	if _, err := packageFingerprint(t.Context(), failed); err == nil {
		t.Fatal("probe error ignored")
	}
	write(dir+"wolfi.packages", "bash\n")
	if changed, err := r.inputs(); err != nil || changed == local {
		t.Fatal("manifest did not invalidate local build", err)
	}
	for _, bad := range []string{"", "--option", "bash;"} {
		write(dir+"wolfi.packages", bad)
		if _, err := packageRequests(dir); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	write(dockerfile, "FROM cgr.dev/chainguard/wolfi-base:latest\n")
	if _, err := packageFingerprint(t.Context(), resolve); err == nil {
		t.Fatal("accepted floating base")
	}
}
