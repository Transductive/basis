package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"
)

type record map[string]string

// Index scans by release and test cases by release and JRE.
func readResults(path string) (map[string]record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("empty report %s", path)
	}
	results := map[string]record{}
	for _, row := range rows[1:] {
		fields := record{}
		for i, k := range rows[0] {
			fields[k] = row[i]
		}
		key := fields["Version"]
		if fields["Engine"] != "" {
			key = fields["Engine"] + "-" + key
		}
		if java := fields["Java"]; java != "" {
			key += "-j" + java
		}
		if results[key] != nil {
			return nil, fmt.Errorf("duplicate %s in %s", key, path)
		}
		results[key] = fields
	}
	return results, nil
}

func verifyRelease(version, base, local string, scan record, tests map[string]map[string]record) (string, error) {
	if scan["ApacheId"] != base || scan["WolfiId"] != local {
		return "", fmt.Errorf("missing or stale scan for %s", version)
	}
	row := fmt.Sprintf("| [%s](scan/%s/comparison.md) | %s | %s | %s | %s |", version, version, scan["ApacheMB"], scan["WolfiMB"], scan["ApacheCVEs"], scan["WolfiCVEs"])
	for _, java := range jres {
		key := version + "-j" + java
		for _, suite := range []string{"smoke", "cluster"} {
			result := tests[suite][key]
			if result["Id"] != local || result["Status"] != "PASS" {
				return "", fmt.Errorf("missing, stale or failed %s result for %s", suite, key)
			}
		}
		row += fmt.Sprintf(" [smoke](tests/smoke/%s.log) / [cluster](tests/cluster/%s.log) |", key, key)
	}
	return row + "\n", nil
}

func verify(rs []release) error {
	scans, err := readResults("dist/scan/comparison.csv")
	if err != nil {
		return err
	}
	tests := map[string]map[string]record{}
	for _, suite := range []string{"smoke", "cluster"} {
		tests[suite], err = readResults("dist/tests/" + suite + "/results.csv")
		if err != nil {
			return err
		}
	}
	var md strings.Builder
	fmt.Fprintf(&md, "# Basis verification\n\nAll linked tests passed. Image IDs matched the scans and local images at %s.\n\n", time.Now().UTC().Format(time.RFC3339))
	md.WriteString("| Release | Apache MB | Wolfi MB | Apache CVEs | Wolfi CVEs | Java 17 | Java 21 |\n|:---|---:|---:|---:|---:|:---|:---|\n")
	for _, r := range rs {
		base, err := inspect(r.upstream)
		if err != nil {
			return err
		}
		local, err := r.localImage()
		if err != nil {
			return err
		}
		row, err := verifyRelease(r.key(), base.ID, local.ID, scans[r.key()], tests)
		if err != nil {
			return err
		}
		md.WriteString(row)
	}
	md.WriteString("\nSizes are local Docker bytes in decimal MB. CVEs count distinct matches per image.\nSee the [OS and Java breakdown](scan/comparison.md) for scanner details. A zero means no detected matches.\n")
	fmt.Print(md.String())
	return os.WriteFile("dist/verification.md", []byte(md.String()), 0644)
}
