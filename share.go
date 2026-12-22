package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"runtime"
)

// Everything listed here lives once, in ~/.claude, and is linked into every
// account. Anything else (login, caches, daemon keys) stays private. Plugins are
// shared through pluginVar instead: Claude records absolute plugin paths, and
// through a link they would point into one account and break when it is removed.
var (
	sharedDirs = []string{
		// conversations; "sessions" lets Claude see what is open in other accounts
		"projects", "file-history", "session-env", "sessions", "tasks", "plans", "paste-cache",
		// configuration
		"skills", "commands", "agents", "hooks", "rules",
		"output-styles", "workflows", "themes", "agent-memory",
	}
	// settings.json must stay shared: it holds cleanupPeriodDays, and an account
	// without it would delete everyone's transcripts after the default 30 days.
	sharedFiles = []string{"settings.json", "history.jsonl", "CLAUDE.md", "keybindings.json"}
)

// share links the shared items of ~/.claude into dir and copies user MCP
// servers. It runs before every launch, so it also repairs missing links.
func share(dir string) error {
	for _, name := range sharedDirs {
		if err := os.MkdirAll(filepath.Join(mainDir(), name), 0o700); err != nil {
			return err
		}
	}
	for name, content := range map[string]string{"settings.json": "{}\n", "history.jsonl": ""} {
		if err := createIfMissing(filepath.Join(mainDir(), name), content); err != nil {
			return err
		}
	}
	for _, name := range append(append([]string{}, sharedDirs...), sharedFiles...) {
		target := filepath.Join(mainDir(), name)
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			continue // optional file the user does not have
		}
		if err := link(target, filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return shareState(filepath.Join(home(), stateFile), filepath.Join(dir, stateFile))
}

func createIfMissing(path, content string) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.WriteString(content)
	return errors.Join(err, f.Close())
}

func isLink(path string) bool {
	_, err := os.Readlink(path)
	return err == nil
}

// link makes path a symlink to target. It replaces a wrong link or an empty
// directory, and never touches real data.
func link(target, path string) error {
	want, err := os.Stat(target)
	if err != nil {
		return err
	}
	if have, err := os.Stat(path); err == nil && os.SameFile(want, have) {
		return nil
	}
	if info, err := os.Lstat(path); err == nil {
		// os.Remove refuses non-empty directories.
		if !isLink(path) && !info.IsDir() || os.Remove(path) != nil {
			return fmt.Errorf("%s is real data, not a link to %s: merge it into there, then delete it", path, target)
		}
	}
	err = os.Symlink(target, path)
	if err != nil && runtime.GOOS == "windows" {
		return fmt.Errorf("%w\nWindows needs Developer Mode for links: Settings > System > For developers", err)
	}
	return err
}

// shareState copies user MCP servers from main's .claude.json (main wins on a
// name clash). A new account also gets the folder trust and onboarding state.
//
// shortcut: takes no lock, so a Claude running in this account can overwrite
// the copy or lose a write; use Claude's lock file if that ever shows up.
func shareState(from, to string) error {
	src, err := readState(from)
	if err != nil {
		return err
	}
	dst, err := readState(to)
	if err != nil {
		return err
	}

	out := map[string]json.RawMessage{}
	if len(dst) == 0 {
		for _, key := range []string{"projects", "hasCompletedOnboarding"} {
			if v, ok := src[key]; ok {
				out[key] = v
			}
		}
	}
	maps.Copy(out, dst)

	servers := map[string]json.RawMessage{}
	for _, state := range []map[string]json.RawMessage{dst, src} {
		if raw, ok := state["mcpServers"]; ok {
			if err := json.Unmarshal(raw, &servers); err != nil {
				return fmt.Errorf("reading mcpServers: %w", err)
			}
		}
	}
	if out["mcpServers"], err = json.Marshal(servers); err != nil {
		return err
	}

	before, err := json.Marshal(dst)
	if err != nil {
		return err
	}
	after, err := json.Marshal(out)
	if err != nil || bytes.Equal(before, after) {
		return err
	}
	tmp := to + ".ccx-tmp"
	if err := os.WriteFile(tmp, after, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, to)
}

func readState(path string) (map[string]json.RawMessage, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var state map[string]json.RawMessage
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return state, nil
}
