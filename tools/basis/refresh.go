package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

type releaseInputs struct {
	Commit    string    `json:"commit"`
	Packages  string    `json:"packages"`
	CheckedAt time.Time `json:"checkedAt"`
}

type refreshDecision struct {
	releaseInputs
	Rebuild bool   `json:"rebuild"`
	Reason  string `json:"reason"`
}

// The first check after 04:00 UTC refreshes advisory data, even if GitHub
// delayed or missed the first scheduled run.
func refreshDay(t time.Time) int64 {
	return t.Add(-4*time.Hour).Unix() / 86400
}

func decideRefresh(current, previous releaseInputs, event string) refreshDecision {
	decision := refreshDecision{releaseInputs: current, Rebuild: true}
	switch {
	case current.Packages == "" || current.Commit == "":
		decision.Reason = "probe failed"
	case event == "push" || event == "workflow_dispatch":
		decision.Reason = event
	case previous.Commit == "" || previous.Packages == "" || previous.CheckedAt.IsZero() || previous.CheckedAt.After(current.CheckedAt):
		decision.Reason = "no valid publication"
	case current.Commit != previous.Commit:
		decision.Reason = "commit changed"
	case current.Packages != previous.Packages:
		decision.Reason = "Wolfi packages changed"
	case refreshDay(current.CheckedAt) != refreshDay(previous.CheckedAt):
		decision.Reason = "daily scan"
	default:
		decision.Rebuild = false
		decision.Reason = "unchanged"
	}
	return decision
}

func publishedInputs(site string) (releaseInputs, error) {
	client := http.Client{Timeout: 20 * time.Second}
	resp, err := client.Get(strings.TrimRight(site, "/") + "/build-inputs.json")
	if err != nil {
		return releaseInputs{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return releaseInputs{}, fmt.Errorf("fetch publication: %s", resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8192))
	if err != nil {
		return releaseInputs{}, err
	}
	var previous releaseInputs
	if err := json.Unmarshal(data, &previous); err != nil {
		return releaseInputs{}, err
	}
	return previous, nil
}

func checkRefresh(task string) error {
	commit := os.Getenv("GITHUB_SHA")
	if commit == "" {
		dir, err := os.Getwd()
		if err != nil {
			return err
		}
		// Compose mounts the checkout under a different UID.
		commit, err = output("git", "-c", "safe.directory="+dir, "rev-parse", "HEAD")
		if err != nil {
			return err
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	packages, err := packageFingerprint(ctx, simulatePackages)
	current := releaseInputs{commit, packages, time.Now().UTC().Truncate(time.Second)}
	if task == "fingerprint" {
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(current)
	}
	event := os.Getenv("GITHUB_EVENT_NAME")
	var previous releaseInputs
	if err == nil && event != "push" && event != "workflow_dispatch" {
		site := os.Getenv("BASIS_SITE_URL")
		if site == "" {
			site = "https://transductive.github.io/basis/"
		}
		previous, err = publishedInputs(site)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Full build required:", err)
	}
	decision := decideRefresh(current, previous, event)
	data, err := json.Marshal(decision)
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return os.WriteFile("dist/refresh.json", append(data, '\n'), 0644)
}
