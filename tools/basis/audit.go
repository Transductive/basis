package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"
)

func auditPath(img image) string { return filepath.Join("dist", "audit", img.ID[len("sha256:"):]) }

func auditImage(img image) error {
	dir := auditPath(img)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	dive, osv := filepath.Join(dir, "dive.json"), filepath.Join(dir, "osv.json")
	_, diveErr := os.Stat(dive)
	if stat, err := os.Stat(osv); diveErr == nil && err == nil && time.Since(stat.ModTime()) < 24*time.Hour {
		return nil
	}
	log, err := os.Create(filepath.Join(dir, "audit.log"))
	if err != nil {
		return err
	}
	defer log.Close()
	archive := filepath.Join(dir, "image.tar")
	defer os.Remove(archive)
	if err := run(log, "docker", "image", "save", "-o", archive, img.ID); err != nil {
		return err
	}
	if diveErr != nil {
		if err := run(log, "dive", "--source", "docker-archive", "--json", dive+".tmp", archive); err != nil {
			return fmt.Errorf("dive: %w", err)
		}
		if err := os.Rename(dive+".tmp", dive); err != nil {
			return err
		}
	}
	err = run(log, "osv-scanner", "scan", "image", "--archive", "--offline", "--download-offline-databases", "--format", "json", "--output-file", osv+".tmp", archive)
	// Exit 1 means packages with findings. All other nonzero statuses are errors.
	var status *exec.ExitError
	if err != nil && (!errors.As(err, &status) || status.ExitCode() != 1) {
		return fmt.Errorf("osv-scanner: %w", err)
	}
	return os.Rename(osv+".tmp", osv)
}

func audit(rs []release) error {
	var wg sync.WaitGroup
	defer wg.Wait()
	limit := 4
	if os.Getenv("GITHUB_ACTIONS") == "true" {
		limit = 1
	}
	jobs := make(chan struct{}, limit)
	failures := make(chan error, len(rs)*2)
	for _, r := range rs {
		local, err := r.localImage()
		if err != nil {
			return err
		}
		base, err := r.upstreamImage(local.OS + "/" + local.Architecture)
		if err != nil {
			return err
		}
		for _, item := range []struct {
			ref string
			img image
		}{{r.upstream, base}, {r.image, local}} {
			ref, img := item.ref, item.img
			jobs <- struct{}{}
			wg.Go(func() {
				defer func() { <-jobs }()
				fmt.Println("Analyzing", ref)
				err := auditImage(img)
				if err != nil {
					failures <- fmt.Errorf("%s: %w", ref, err)
				} else {
					fmt.Println("Analyzed", ref)
				}
			})
		}
	}
	wg.Wait()
	close(failures)
	var errs []error
	for err := range failures {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
