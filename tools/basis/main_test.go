package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestPublicImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	data := `{"CreatedAt":"2026-06-01T22:00:00-04:00",
		"Metadata":{"ImageID":"local","ImageConfig":{"Env":["PRIVATE_HOST_DATA"]}},
		"Results":[{"Class":"os-pkgs","Packages":[{}]},
			{"Type":"jar","Packages":[{"Path":"PRIVATE_HOST_DATA"}]}]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	img, err := publicImage(path, "local", "100.0")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range metrics {
		if _, ok := img.Counts[key]; !ok {
			t.Errorf("missing %s", key)
		}
	}
	encoded, err := json.Marshal(img)
	if err != nil || strings.Contains(string(encoded), "PRIVATE_HOST_DATA") ||
		!strings.Contains(string(encoded), "2026-06-02T02:00:00Z") {
		t.Fatalf("unexpected public report %s (%v)", encoded, err)
	}
	if _, err := publicImage(path, "different", "100.0"); err == nil {
		t.Error("accepted a mismatched image ID")
	}
}

func TestSnapshotRejectsPartialMatrix(t *testing.T) {
	t.Setenv("FLINK_VERSION", "2.4.0")
	if err := snapshot(nil); err == nil || !strings.Contains(err.Error(), "FLINK_VERSION") {
		t.Fatalf("expected release filter rejection, got %v", err)
	}
}

func TestBakePlanAndExport(t *testing.T) {
	const target = `{"args":{"FLINK_VERSION":"2.4.0","FLINK_IMAGE":"upstream"},"tags":["basis/flink-jvm:2.4.0-wolfi","basis/flink-jvm:2.4.0"]}`
	plan := `{"target":{"flink-2-4-0":` + target + `}}`
	rs, err := parsePlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	want := []release{{"flink-2-4-0", "2.4.0", "upstream", "basis/flink-jvm:2.4.0", "basis/flink-jvm:2.4.0-wolfi"}}
	if !slices.Equal(rs, want) {
		t.Fatalf("unexpected releases %v", rs)
	}
	if !slices.Contains(exportArgs(rs), "flink-2-4-0.output=type=oci,dest=dist/flink-jvm-2.4.0-wolfi.tar") {
		t.Fatal(exportArgs(rs))
	}
	for _, bad := range []string{
		"{}",
		strings.Replace(plan, `,"basis/flink-jvm:2.4.0"`, "", 1),
		strings.Replace(plan, `2.4.0"]`, `latest"]`, 1),
		strings.Replace(plan, "-wolfi", "-alpine", 1),
		strings.Replace(plan, "2.4.0", "../bad", 1),
		`{"target":{"a":` + target + `,"b":` + target + `}}`,
	} {
		if _, err := parsePlan(bad); err == nil {
			t.Errorf("accepted invalid plan %s", bad)
		}
	}
}

func TestRunArgs(t *testing.T) {
	for _, java := range []string{"17", "21"} {
		args := runArgs(java)
		for _, flag := range []string{"--pull=never", "--cap-drop=ALL", "--security-opt=no-new-privileges"} {
			if !slices.Contains(args, flag) {
				t.Errorf("missing %s for %s", flag, java)
			}
		}
		if slices.Contains(args, "JAVA_VERSION=21") != (java == "21") || slices.Contains(args, "JAVA_VERSION=17") {
			t.Errorf("wrong JRE selection %v", args)
		}
	}
}

func TestSummarize(t *testing.T) {
	data := `{"Metadata":{"ImageID":"example"},"Results":[
 {"Class":"os-pkgs","Packages":[{}],"Vulnerabilities":[
 {"VulnerabilityID":"CVE-1","Severity":"LOW","FixedVersion":"1"},
 {"VulnerabilityID":"CVE-2","Severity":"UNKNOWN"}]},
 {"Type":"jar","Packages":[{},{}],"Vulnerabilities":[
 {"VulnerabilityID":"CVE-1","Severity":"HIGH"},
 {"VulnerabilityID":"CVE-1","Severity":"MEDIUM"},
 {"VulnerabilityID":"GHSA-1"}]}]}`
	got, err := summarize([]byte(data), "example")
	if err != nil {
		t.Fatal(err)
	}
	want := counts{"OS packages": 1, "Java packages": 2, "CVE findings": 4, "Distinct CVEs": 2,
		"With a published fix": 1, "High": 1, "Unknown": 1, "Other advisory IDs": 1, "OS CVEs": 2, "Java CVEs": 1}
	if !maps.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, bad := range []string{
		strings.Replace(data, "example", "changed", 1),
		strings.Replace(data, "jar", "other", 1),
		strings.Replace(data, "os-pkgs", "other", 1),
	} {
		if _, err := summarize([]byte(bad), "example"); err == nil {
			t.Error("accepted stale or incomplete report")
		}
	}
}

func TestVerification(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.csv")
	rows := [][]string{
		{"Version", "Image", "Id", "Java", "Status"},
		{"2.4.0", "tag", "local", "17", "PASS"},
		{"2.4.0", "tag", "local", "21", "PASS"},
	}
	if err := writeCSV(path, rows); err != nil {
		t.Fatal(err)
	}
	cases, err := readResults(path)
	if err != nil {
		t.Fatal(err)
	}
	tests := map[string]map[string]record{"smoke": cases}
	scan := record{"ApacheId": "base", "WolfiId": "local"}
	check := func(ok bool) {
		t.Helper()
		_, err := verifyRelease("2.4.0", "base", "local", scan, tests)
		if (err == nil) != ok {
			t.Fatalf("expected success=%v, got %v", ok, err)
		}
	}
	check(false) // Missing cluster results.
	tests["cluster"], err = readResults(path)
	if err != nil {
		t.Fatal(err)
	}
	check(true)
	scan["ApacheId"] = "stale"
	check(false)
	scan["ApacheId"] = "base"
	cases["2.4.0-j17"]["Status"] = "FAIL"
	check(false)
	cases["2.4.0-j17"]["Status"] = "PASS"
	tests["cluster"]["2.4.0-j21"]["Id"] = "stale"
	check(false)
	tests["cluster"]["2.4.0-j21"]["Id"] = "local"
	delete(cases, "2.4.0-j21")
	check(false)
	if err := writeCSV(path, append(rows, rows[1])); err != nil {
		t.Fatal(err)
	}
	if _, err := readResults(path); err == nil {
		t.Error("accepted duplicate test result")
	}
}
