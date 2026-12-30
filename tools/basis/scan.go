package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

var severities = []string{"Unknown", "Low", "Medium", "High", "Critical"}
var metrics = []string{"Distinct CVEs", "Critical", "High", "Medium", "Low", "Unknown", "With a published fix", "OS CVEs", "Java CVEs", "CVE findings", "Other advisory IDs", "OS packages", "Java packages"}

type counts map[string]int

type scannerInfo struct {
	Version                 string
	VulnerabilityDB, JavaDB struct{ UpdatedAt string }
}

func summarize(data []byte, id string) (counts, error) {
	var report struct {
		Metadata struct{ ImageID string }
		Results  []struct {
			Class, Type     string
			Packages        []struct{}
			Vulnerabilities []struct{ VulnerabilityID, Severity, FixedVersion string }
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	if report.Metadata.ImageID != id {
		return nil, fmt.Errorf("Trivy image ID mismatch for %s", id)
	}
	m := counts{}
	highest := map[string]int{}
	fixed, other, osIDs, javaIDs := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range report.Results {
		isOS, isJava := r.Class == "os-pkgs", r.Type == "jar"
		if isOS {
			m["OS packages"] += len(r.Packages)
		}
		if isJava {
			m["Java packages"] += len(r.Packages)
		}
		for _, v := range r.Vulnerabilities {
			key := v.VulnerabilityID
			if key == "" {
				continue
			}
			if !strings.HasPrefix(key, "CVE-") {
				other[key] = true
				continue
			}
			m["CVE findings"]++
			if isOS {
				osIDs[key] = true
			}
			if isJava {
				javaIDs[key] = true
			}
			if v.FixedVersion != "" {
				fixed[key] = true
			}
			rank := slices.IndexFunc(severities, func(s string) bool { return strings.EqualFold(s, v.Severity) })
			highest[key] = max(highest[key], rank)
		}
	}
	if m["OS packages"] == 0 || m["Java packages"] == 0 {
		return nil, fmt.Errorf("missing OS or Java inventory for %s", id)
	}
	for _, rank := range highest {
		m[severities[rank]]++
	}
	m["Distinct CVEs"] = len(highest)
	m["With a published fix"] = len(fixed)
	m["Other advisory IDs"] = len(other)
	m["OS CVEs"], m["Java CVEs"] = len(osIDs), len(javaIDs)
	return m, nil
}

func trivy(args ...string) error {
	common := []string{"image", "--no-progress", "--disable-telemetry", "--skip-version-check", "--timeout", "15m"}
	return run(os.Stderr, "trivy", append(common, args...)...)
}

func measure(path, ref, platform, id string) (counts, error) {
	err := trivy("--image-src", "docker", "--platform", platform, "--scanners", "vuln",
		"--pkg-types", "os,library", "--list-all-pkgs", "--ignore-unfixed=false", "--ignorefile", "",
		"--skip-db-update", "--skip-java-db-update", "--offline-scan", "--format", "json", "--output", path, ref)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return summarize(data, id)
}

func compare(r release, scanner string) ([]string, error) {
	local, err := r.localImage()
	if err != nil {
		return nil, err
	}
	platform := local.OS + "/" + local.Architecture
	fmt.Printf("Comparing Flink %s on %s\n", r.version, platform)
	base, err := inspect(r.upstream)
	if err != nil {
		// Remote builders may have the source only in the build cache.
		if err := run(os.Stderr, "docker", "pull", "--quiet", "--platform", platform, r.upstream); err != nil {
			return nil, err
		}
		base, err = inspect(r.upstream)
		if err != nil {
			return nil, err
		}
	}
	if base.OS != local.OS || base.Architecture != local.Architecture {
		return nil, fmt.Errorf("platform mismatch for %s", r.version)
	}
	dir := "dist/scan/" + r.version + "/"
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}
	a, err := measure(dir+"upstream.json", r.upstream, platform, base.ID)
	if err != nil {
		return nil, err
	}
	b, err := measure(dir+"wolfi.json", r.image, platform, local.ID)
	if err != nil {
		return nil, err
	}

	var md strings.Builder
	fmt.Fprintf(&md, "# Flink %s image comparison (%s)\n\n- Apache Flink  %s\n- Basis Wolfi  %s (%s)\n\n", r.version, platform, r.upstream, r.image, local.ID)
	fmt.Fprintf(&md, "Scanned %s with %s\n\n", time.Now().UTC().Format(time.RFC3339), scanner)
	md.WriteString("| Metric | Apache Flink | Basis Wolfi | Change |\n|:---|---:|---:|---:|\n")
	mb := func(img image) float64 { return float64((img.Size+50000)/100000) / 10 }
	fmt.Fprintf(&md, "| Docker size (MB) | %.1f | %.1f | %+.1f |\n", mb(base), mb(local), mb(local)-mb(base))
	for _, key := range metrics {
		fmt.Fprintf(&md, "| %s | %d | %d | %d |\n", key, a[key], b[key], b[key]-a[key])
	}
	md.WriteString("\nDocker size uses local bytes in decimal MB. Change is Wolfi minus Apache.\nEach CVE counts once at its highest severity. Findings include repeated package matches.\nBundled dependencies can be missed.\n")
	row := []string{r.version, platform, fmt.Sprintf("%.1f", mb(base)), fmt.Sprintf("%.1f", mb(local))}
	for _, key := range []string{"Distinct CVEs", "OS CVEs", "Java CVEs"} {
		row = append(row, strconv.Itoa(a[key]), strconv.Itoa(b[key]))
	}
	return append(row, base.ID, local.ID), os.WriteFile(dir+"comparison.md", []byte(md.String()), 0644)
}

func scan(rs []release) error {
	// Refresh both databases once, then freeze them for every pair.
	for _, flag := range []string{"--download-db-only", "--download-java-db-only"} {
		if err := trivy(flag); err != nil {
			return err
		}
	}
	data, err := output("trivy", "version", "--format", "json")
	if err != nil {
		return err
	}
	var info scannerInfo
	if err := json.Unmarshal([]byte(data), &info); err != nil {
		return err
	}
	if err := os.MkdirAll("dist/scan", 0755); err != nil {
		return err
	}
	if err := os.WriteFile("dist/scan/scanner.json", []byte(data), 0644); err != nil {
		return err
	}
	scanner := fmt.Sprintf("Trivy %s | Vulnerability DB %s | Java DB %s", info.Version, info.VulnerabilityDB.UpdatedAt, info.JavaDB.UpdatedAt)
	rows := [][]string{{"Version", "Platform", "ApacheMB", "WolfiMB", "ApacheCVEs", "WolfiCVEs", "ApacheOS", "WolfiOS", "ApacheJava", "WolfiJava", "ApacheId", "WolfiId"}}
	var md strings.Builder
	fmt.Fprintf(&md, "# Flink image comparisons\n\n%s\n\n", scanner)
	md.WriteString("| Flink | Apache MB | Wolfi MB | Apache CVEs | Wolfi CVEs | Apache OS | Wolfi OS | Apache Java | Wolfi Java |\n|:---|---:|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, r := range rs {
		row, err := compare(r, scanner)
		if err != nil {
			return fmt.Errorf("Flink %s: %w", r.version, err)
		}
		rows = append(rows, row)
		fmt.Fprintf(&md, "| [%s](%s/comparison.md) | %s |\n", r.version, r.version, strings.Join(row[2:10], " | "))
	}
	md.WriteString("\nSizes are local Docker bytes in decimal MB. Each CVE counts once per image. OS and Java counts can overlap. A zero means no detected matches.\n")
	if err := writeCSV("dist/scan/comparison.csv", rows); err != nil {
		return err
	}
	fmt.Print(md.String())
	return os.WriteFile("dist/scan/comparison.md", []byte(md.String()), 0644)
}
