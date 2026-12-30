package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPublicImage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	data := `{"CreatedAt":"2026-06-01T22:00:00-04:00",
		"Metadata":{"ImageID":"local","ImageConfig":{"Env":["PRIVATE_HOST_DATA"]}},
		"Results":[{"Class":"os-pkgs","Packages":[{}],"Vulnerabilities":[
			{"PkgName":"headers","VulnerabilityID":"CVE-1"},
			{"PkgName":"headers","VulnerabilityID":"CVE-1"},
			{"PkgName":"lib","VulnerabilityID":"CVE-1"},
			{"PkgName":"headers","VulnerabilityID":"OTHER-1"}]},
			{"Type":"jar","Packages":[{"Path":"PRIVATE_HOST_DATA"}],
			"Vulnerabilities":[{"PkgName":"headers","VulnerabilityID":"CVE-2"}]}]}`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	img, err := publicImage(path, "local", "100.0")
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(img.osPackageCVEs, map[string]int{"headers": 1, "lib": 1}) || img.Counts["OS CVEs"] != 1 {
		t.Fatalf("wrong distinct package or image counts: %+v", img)
	}
	got := packageFindings(img.osPackageCVEs, map[string]int{"lib": 4, "new": 3})
	if !slices.Equal(got, []packageFinding{{"lib", 1, 4}, {"new", 0, 3}, {"headers", 1, 0}}) {
		t.Fatalf("wrong OS package comparison: %+v", got)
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
	for _, name := range []string{"FLINK_VERSION", "SPARK_VERSION", "FLINK_RELEASES", "SPARK_RELEASES"} {
		t.Setenv(name, "")
	}
	for _, name := range []string{"FLINK_VERSION", "SPARK_VERSION", "FLINK_RELEASES", "SPARK_RELEASES"} {
		t.Setenv(name, "4.1.4")
		if err := snapshot(nil); err == nil || !strings.Contains(err.Error(), name) {
			t.Fatalf("expected %s rejection, got %v", name, err)
		}
		t.Setenv(name, "")
	}
}

func TestBakePlanAndExport(t *testing.T) {
	const target = `{"args":{"FLINK_VERSION":"2.4.0","FLINK_IMAGE":"upstream"},"tags":["basis/flink-jvm:2.4.0-wolfi","basis/flink-jvm:2.4.0"]}`
	plan := `{"target":{"flink-2-4-0":` + target + `}}`
	rs, err := parsePlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 1 || rs[0].image != "basis/flink-jvm:2.4.0" || rs[0].alias != "basis/flink-jvm:2.4.0-wolfi" || rs[0].upstream != "upstream" {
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

func TestNewestFirst(t *testing.T) {
	rs := []scanPair{{Engine: "spark", Version: "4.1.9"}, {Engine: "spark", Version: "4.1.10"}, {Engine: "spark", Version: "4.0.11"}}
	slices.SortFunc(rs, newestFirst)
	if rs[0].Version != "4.1.10" {
		t.Fatal("wrong latest release", rs[0])
	}
}

func TestSparkPlan(t *testing.T) {
	const plan = `{"target":{"spark-4-1-4":{"dockerfile":"containers/apache-spark/wolfi.Dockerfile","args":{"SPARK_VERSION":"4.1.4","SPARK_IMAGE":"apache/spark@sha256:1234"},"tags":["basis/spark-jvm-python3:4.1.4","basis/spark-jvm-python3:4.1.4-wolfi"]}}}`
	rs, err := parsePlan(plan)
	if err != nil || len(rs) != 1 || rs[0].key() != "spark-4.1.4" || rs[0].repository != "spark-jvm-python3" {
		t.Fatalf("unexpected Spark plan %v, %v", rs, err)
	}
	if !slices.Contains(exportArgs(rs), "spark-4-1-4.output=type=oci,dest=dist/spark-jvm-python3-4.1.4-wolfi.tar") {
		t.Fatal(exportArgs(rs))
	}
}

func TestFingerprint(t *testing.T) {
	img := image{OS: "linux", Architecture: "amd64", Config: json.RawMessage(`{"User":"9999"}`)}
	img.RootFS.Layers = []string{"first", "second"}
	original := img.fingerprint()
	img.ID, img.Created = "different", time.Now()
	if original != img.fingerprint() {
		t.Error("creation metadata changed fingerprint")
	}
	slices.Reverse(img.RootFS.Layers)
	if original == img.fingerprint() {
		t.Error("ignored layer order")
	}
	slices.Reverse(img.RootFS.Layers)
	img.Config = json.RawMessage(`{"User":"0"}`)
	if original == img.fingerprint() {
		t.Error("ignored user change")
	}
}

func TestPublication(t *testing.T) {
	p := publication{Content: digest([]byte("runtime")), Digest: digest([]byte("manifest")), Published: time.Unix(1700000000, 0)}
	if got, err := receipt(p, p.Content); err != nil || got == nil || got.Digest != p.Digest {
		t.Fatal(got, err)
	}
	if got, err := receipt(p, "new runtime"); err != nil || got != nil {
		t.Fatal("accepted stale publication")
	}
	bad := p
	bad.Digest = "latest"
	if _, err := receipt(bad, p.Content); err == nil {
		t.Fatal("accepted tag as digest")
	}
	p.Published = time.Now().Add(time.Hour)
	if _, err := receipt(p, p.Content); err == nil {
		t.Fatal("accepted future publication")
	}
}

func TestAdvisoryDiff(t *testing.T) {
	ids, err := advisoryIDs([]byte(`{"results":[{"packages":[{"vulnerabilities":[{"id":"z"},{"id":"a"}]},{"vulnerabilities":[{"id":"z"}]}]}]}`))
	if err != nil || !slices.Equal(ids, []string{"a", "z"}) {
		t.Fatal(ids, err)
	}
	if _, err := advisoryIDs([]byte("{}")); err == nil {
		t.Fatal("accepted incomplete OSV data")
	}
	d := difference(ids, []string{"z", "b", "b"})
	if !slices.Equal(d.UpstreamOnly, []string{"a"}) || !slices.Equal(d.Both, []string{"z"}) || !slices.Equal(d.BasisOnly, []string{"b"}) {
		t.Fatal(d)
	}
}
