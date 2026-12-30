package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

// Only publish summary fields. Raw Trivy reports can include host and image metadata.
type scanImage struct {
	ID      string
	MB      string
	Counts  counts
	Scanned time.Time
}

type scanPair struct {
	Version, Platform, Source, Tag, Alias string
	Apache, Basis                         scanImage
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
	var meta struct{ CreatedAt time.Time }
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
	return scanImage{id, mb, totals, meta.CreatedAt.UTC().Truncate(time.Second)}, nil
}

// Check the IDs before replacing the public file.
func snapshot(rs []release) error {
	if os.Getenv("FLINK_VERSION") != "" || os.Getenv("FLINK_RELEASES") != "" {
		return errors.New("unset FLINK_VERSION and FLINK_RELEASES to refresh the complete site")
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
	for _, r := range rs {
		row := rows[r.version]
		dir := "dist/scan/" + r.version + "/"
		a, err := publicImage(dir+"upstream.json", row["ApacheId"], row["ApacheMB"])
		if err != nil {
			return err
		}
		b, err := publicImage(dir+"wolfi.json", row["WolfiId"], row["WolfiMB"])
		if err != nil {
			return err
		}
		report.Releases = append(report.Releases, scanPair{r.version, row["Platform"], r.upstream, r.image, r.alias, a, b})
	}
	slices.Reverse(report.Releases)
	data, err = json.MarshalIndent(report, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile("site/static/scan.json", append(data, '\n'), 0644)
}
