package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Only publish summary fields. Raw Trivy reports can include host and image metadata.
type scanImage struct {
	ID            string
	MB            string
	Counts        counts
	osPackageCVEs map[string]int
	Scanned       time.Time
	cves          []string
}

type scanPair struct {
	Key, Engine, Repository               string
	Version, Platform, Source, Tag, Alias string
	Apache, Basis                         scanImage
	Built                                 time.Time
	Content                               string
	Publication                           *publication
}

type publication struct {
	Content, Digest string
	Published       time.Time
}

// The first entry for an engine supplies the directory's latest FROM line.
func newestFirst(a, b scanPair) int {
	if a.Engine != b.Engine {
		return strings.Compare(b.Engine, a.Engine)
	}
	// Bake versions consist of three decimal components. Compare numerically
	// so a .10 patch takes precedence over .9.
	return slices.CompareFunc(strings.Split(b.Version, "."), strings.Split(a.Version, "."), func(x, y string) int {
		return cmp.Or(cmp.Compare(len(x), len(y)), strings.Compare(x, y))
	})
}

func receipt(p publication, content string) (*publication, error) {
	if p.Content != content {
		return nil, nil
	}
	if !regexp.MustCompile("^sha256:[a-f0-9]{64}$").MatchString(p.Digest) || p.Published.IsZero() || p.Published.After(time.Now()) {
		return nil, errors.New("invalid registry digest or publication timestamp")
	}
	p.Published = p.Published.UTC()
	return &p, nil
}

func publicImage(path, id, mb string) (scanImage, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return scanImage{}, err
	}
	totals, err := summarize(data, id)
	if err != nil {
		return scanImage{}, err
	}
	var meta struct {
		CreatedAt time.Time
		Results   []struct {
			Class           string
			Vulnerabilities []struct{ VulnerabilityID, PkgName string }
		}
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return scanImage{}, err
	}
	if meta.CreatedAt.IsZero() {
		return scanImage{}, fmt.Errorf("missing scan date in %s", path)
	}
	for _, key := range metrics {
		if _, ok := totals[key]; !ok {
			totals[key] = 0
		}
	}
	var cves []string
	byPackage := map[string]map[string]bool{}
	for _, result := range meta.Results {
		for _, v := range result.Vulnerabilities {
			if !strings.HasPrefix(v.VulnerabilityID, "CVE-") {
				continue
			}
			cves = append(cves, v.VulnerabilityID)
			if result.Class == "os-pkgs" && v.PkgName != "" {
				if byPackage[v.PkgName] == nil {
					byPackage[v.PkgName] = map[string]bool{}
				}
				byPackage[v.PkgName][v.VulnerabilityID] = true
			}
		}
	}
	packages := map[string]int{}
	for name, ids := range byPackage {
		packages[name] = len(ids)
	}
	return scanImage{ID: id, MB: mb, Counts: totals, osPackageCVEs: packages, Scanned: meta.CreatedAt.UTC().Truncate(time.Second), cves: cves}, nil
}

// Check the IDs before replacing the public file.
func snapshot(rs []release) error {
	for _, name := range []string{"FLINK_VERSION", "FLINK_RELEASES", "SPARK_VERSION", "SPARK_RELEASES"} {
		if os.Getenv(name) != "" {
			return fmt.Errorf("unset %s to refresh the complete site", name)
		}
	}
	if err := verify(rs); err != nil {
		return err
	}
	rows, err := readResults("dist/scan/comparison.csv")
	if err != nil {
		return err
	}
	var report struct {
		Scanner  scannerInfo
		Releases []scanPair
	}
	data, err := os.ReadFile("dist/scan/scanner.json")
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, &report.Scanner); err != nil {
		return err
	}
	if report.Scanner.Version == "" || report.Scanner.VulnerabilityDB.UpdatedAt == "" || report.Scanner.JavaDB.UpdatedAt == "" {
		return errors.New("incomplete Trivy database metadata")
	}
	data, err = os.ReadFile("site/publications.json")
	if err != nil {
		return err
	}
	var publications map[string]publication
	if err := json.Unmarshal(data, &publications); err != nil {
		return err
	}
	reports := map[string]comparison{}
	for _, r := range rs {
		row := rows[r.key()]
		dir := "dist/scan/" + r.key() + "/"
		a, err := publicImage(dir+"upstream.json", row["ApacheId"], row["ApacheMB"])
		if err != nil {
			return err
		}
		b, err := publicImage(dir+"wolfi.json", row["WolfiId"], row["WolfiMB"])
		if err != nil {
			return err
		}
		img, err := inspect(b.ID)
		if err != nil {
			return err
		}
		pair := scanPair{
			Key: r.key(), Engine: r.engine, Repository: r.repository, Version: r.version,
			Platform: row["Platform"], Source: r.upstream, Tag: r.image, Alias: r.alias,
			Apache: a, Basis: b, Built: img.Created.UTC().Truncate(time.Second), Content: img.fingerprint(),
		}
		pair.Publication, err = receipt(publications[r.image], pair.Content)
		if err != nil {
			return err
		}
		reports[r.key()], err = reportFor(pair)
		if err != nil {
			return fmt.Errorf("%s audit: %w", r.key(), err)
		}
		report.Releases = append(report.Releases, pair)
	}
	for _, dir := range []string{"site/static/reports", "site/content/reports"} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}
	for key, report := range reports {
		if err := writeReport(key, report); err != nil {
			return err
		}
	}
	slices.SortFunc(report.Releases, newestFirst)
	data, err = json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("site/static/scan.json", append(data, '\n'), 0644)
}
