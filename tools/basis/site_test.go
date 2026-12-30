package main

import (
	"testing"
	"time"
)

func TestPublicationGate(t *testing.T) {
	r := release{engine: "spark", repository: "spark-jvm-python3", version: "4.1.4", upstream: "pinned", image: "local", alias: "wolfi"}
	now := time.Now().UTC().Add(-time.Minute)
	scanner := scannerInfo{Version: "test"}
	scanner.JavaDB.UpdatedAt = "java"
	scanner.VulnerabilityDB.UpdatedAt = "os"
	img := scanImage{ID: digest([]byte("id")), Scanned: now, Counts: counts{"Distinct CVEs": 1}}
	summary := auditSummary{Layers: []layer{{DigestID: "first"}}, OSVScanned: now}
	b := bundle{
		Pair:   scanPair{Key: r.key(), Engine: r.engine, Version: r.version, Repository: r.repository, Tag: r.image, Alias: r.alias, Source: r.upstream, Platform: "linux/amd64", Scanner: &scanner, Apache: img, Basis: img, Built: now, Content: digest([]byte("content"))},
		Report: comparison{Apache: summary, Basis: summary, CVEs: difference([]string{"CVE-1"}, []string{"CVE-1"})},
	}
	if b.validate(r, false) != nil || b.validate(r, true) == nil {
		t.Fatal("expected preflight only without receipt")
	}
	b.Pair.Publication = &publication{Published: now, Digest: digest([]byte("manifest")), Content: b.Pair.Content}
	if err := b.validate(r, true); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*bundle){
		"wrong source":    func(b *bundle) { b.Pair.Source = "other" },
		"wrong tag":       func(b *bundle) { b.Pair.Alias = "other" },
		"stale content":   func(b *bundle) { b.Pair.Content = digest([]byte("stale")) },
		"no layers":       func(b *bundle) { b.Report.Apache.Layers = nil },
		"missing scan":    func(b *bundle) { b.Pair.Scanner = nil },
		"counts disagree": func(b *bundle) { b.Report.CVEs.Both = nil },
	} {
		broken := b
		change(&broken)
		if broken.validate(r, true) == nil {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestMissingBundles(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, key := range []string{"FLINK_VERSION", "SPARK_VERSION", "SPARK_RELEASES", "FLINK_RELEASES"} {
		t.Setenv(key, "")
	}
	if err := assemble([]release{{engine: "flink", version: "2.4.0"}}, true); err == nil {
		t.Error("accepted missing bundle directory")
	}
}
