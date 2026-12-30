package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type layer struct {
	DigestID  string
	SizeBytes int64
}

type auditSummary struct {
	Layers           []layer
	InefficientBytes int64
	OSVCount         int
	OSVScanned       time.Time
}

type differences struct {
	UpstreamOnly, Both, BasisOnly []string
}

func difference(before, after []string) differences {
	left, right := map[string]bool{}, map[string]bool{}
	for _, id := range before {
		left[id] = true
	}
	for _, id := range after {
		right[id] = true
	}
	d := differences{[]string{}, []string{}, []string{}}
	for _, id := range slices.Sorted(maps.Keys(left)) {
		if right[id] {
			d.Both = append(d.Both, id)
		} else {
			d.UpstreamOnly = append(d.UpstreamOnly, id)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(right)) {
		if !left[id] {
			d.BasisOnly = append(d.BasisOnly, id)
		}
	}
	return d
}

// Project only IDs. Raw OSV output repeats advisory histories across packages.
func advisoryIDs(data []byte) ([]string, error) {
	var report struct {
		Results []struct {
			Packages []struct{ Vulnerabilities []struct{ ID string } }
		}
	}
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, err
	}
	if report.Results == nil {
		return nil, fmt.Errorf("missing OSV results")
	}
	ids := map[string]bool{}
	for _, r := range report.Results {
		for _, p := range r.Packages {
			for _, v := range p.Vulnerabilities {
				if v.ID != "" {
					ids[v.ID] = true
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(ids)), nil
}

func readAudit(img image) (auditSummary, []string, error) {
	var summary auditSummary
	dir := auditPath(img)
	data, err := os.ReadFile(filepath.Join(dir, "dive.json"))
	if err != nil {
		return summary, nil, err
	}
	var dive struct {
		Layer []layer
		Image struct{ InefficientBytes int64 }
	}
	if err := json.Unmarshal(data, &dive); err != nil {
		return summary, nil, err
	}
	if len(dive.Layer) == 0 || len(dive.Layer) != len(img.RootFS.Layers) {
		return summary, nil, fmt.Errorf("layer count mismatch on %s", img.ID)
	}
	for n, l := range dive.Layer {
		if l.DigestID != img.RootFS.Layers[n] {
			return summary, nil, fmt.Errorf("layer %d mismatch on %s", n, img.ID)
		}
	}
	summary.Layers = dive.Layer
	summary.InefficientBytes = dive.Image.InefficientBytes
	path := filepath.Join(dir, "osv.json")
	info, err := os.Stat(path)
	if err != nil {
		return summary, nil, err
	}
	summary.OSVScanned = info.ModTime().UTC().Truncate(time.Second)
	data, err = os.ReadFile(path)
	if err != nil {
		return summary, nil, err
	}
	ids, err := advisoryIDs(data)
	summary.OSVCount = len(ids)
	return summary, ids, err
}

type comparison struct {
	Apache, Basis auditSummary
	CVEs, OSV     differences
	OSPackages    []packageFinding
}

type packageFinding struct {
	Name            string
	Upstream, Basis int
}

func packageFindings(upstream, basis map[string]int) []packageFinding {
	names := maps.Clone(upstream)
	if names == nil {
		names = map[string]int{}
	}
	maps.Copy(names, basis)
	rows := make([]packageFinding, 0, len(names))
	for name := range names {
		rows = append(rows, packageFinding{name, upstream[name], basis[name]})
	}
	slices.SortFunc(rows, func(a, b packageFinding) int {
		return cmp.Or(cmp.Compare(max(b.Upstream, b.Basis), max(a.Upstream, a.Basis)), strings.Compare(a.Name, b.Name))
	})
	return rows
}

func reportFor(pair scanPair) (comparison, error) {
	var result comparison
	var before, after []string
	for _, side := range []struct {
		img     scanImage
		summary *auditSummary
		ids     *[]string
	}{
		{pair.Apache, &result.Apache, &before}, {pair.Basis, &result.Basis, &after},
	} {
		img, err := inspect(side.img.ID)
		if err != nil {
			return result, err
		}
		*side.summary, *side.ids, err = readAudit(img)
		if err != nil {
			return result, err
		}
	}
	result.CVEs = difference(pair.Apache.cves, pair.Basis.cves)
	result.OSPackages = packageFindings(pair.Apache.osPackageCVEs, pair.Basis.osPackageCVEs)
	result.OSV = difference(before, after)
	return result, nil
}

// Keep versioned data separate so the homepage never loads full advisory lists.
func writeReport(key string, report comparison) error {
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	if err := os.WriteFile("site/static/reports/"+key+".json", append(data, '\n'), 0644); err != nil {
		return err
	}
	slug := strings.ReplaceAll(key, ".", "-")
	page := fmt.Sprintf("+++\ntitle = %q\nslug = %q\ntemplate = \"report.html\"\n[extra]\nkey = %q\n+++\n", key, slug, key)
	return os.WriteFile("site/content/reports/"+slug+".md", []byte(page), 0644)
}
