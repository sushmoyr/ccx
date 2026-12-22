package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

const usageURL = "https://api.anthropic.com/api/oauth/usage"

type window struct {
	Utilization float64   `json:"utilization"`
	ResetsAt    time.Time `json:"resets_at"`
}

type usageReport struct {
	FiveHour *window `json:"five_hour"`
	SevenDay *window `json:"seven_day"`
}

func status() error {
	names, err := accounts()
	if err != nil {
		return err
	}
	lines := make([]string, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lines[i] = statusLine(name)
		}()
	}
	wg.Wait()

	fmt.Printf("%-16s %-22s %-22s %s\n", "ACCOUNT", "5 HOURS", "7 DAYS", "EMAIL")
	for _, line := range lines {
		fmt.Println(line)
	}
	return nil
}

func statusLine(name string) string {
	report, err := fetchUsage(name)
	if err != nil {
		return fmt.Sprintf("%-16s %-45s %s", name, err, email(name))
	}
	return fmt.Sprintf("%-16s %-22s %-22s %s", name, report.FiveHour, report.SevenDay, email(name))
}

func (w *window) String() string {
	if w == nil {
		return "-"
	}
	s := fmt.Sprintf("%.0f%% used", w.Utilization)
	if w.ResetsAt.IsZero() {
		return s
	}
	layout := "15:04"
	if time.Until(w.ResetsAt) > 24*time.Hour {
		layout = "Mon 15:04"
	}
	return s + ", " + w.ResetsAt.Local().Format(layout)
}

// fetchUsage asks Anthropic for the account's plan usage. It never refreshes
// the token: that is Claude Code's job.
func fetchUsage(name string) (*usageReport, error) {
	dir, err := configDir(name)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(dir, ".credentials.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("not signed in: ccx login %s", name)
	}
	if err != nil {
		return nil, err
	}
	var creds struct {
		ClaudeAiOauth struct {
			AccessToken string `json:"accessToken"`
			ExpiresAt   int64  `json:"expiresAt"`
		} `json:"claudeAiOauth"`
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		return nil, errors.New("unreadable .credentials.json")
	}
	oauth := creds.ClaudeAiOauth
	if oauth.AccessToken == "" {
		return nil, fmt.Errorf("not signed in: ccx login %s", name)
	}
	expired := fmt.Errorf("token expired: run ccx %s to refresh", name)
	if time.UnixMilli(oauth.ExpiresAt).Before(time.Now()) {
		return nil, expired
	}

	req, err := http.NewRequest(http.MethodGet, usageURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+oauth.AccessToken)
	req.Header.Set("anthropic-beta", "oauth-2025-04-20")
	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("cannot reach api.anthropic.com")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, expired
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("usage unavailable: HTTP " + resp.Status)
	}
	var report usageReport
	if err := json.NewDecoder(resp.Body).Decode(&report); err != nil {
		return nil, errors.New("unexpected usage response")
	}
	return &report, nil
}
