package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// fakeHome points ccx at an empty home holding a small ~/.claude.
func fakeHome(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("USERPROFILE", dir)
	put(t, filepath.Join(dir, ".claude", "projects", "p", "old.jsonl"), "old")
	put(t, filepath.Join(dir, ".claude", "settings.json"), `{"cleanupPeriodDays":365}`)
	put(t, filepath.Join(dir, ".claude", ".credentials.json"), "main-secret")
	put(t, filepath.Join(dir, ".claude.json"),
		`{"mcpServers":{"a":{"command":"main"}},"projects":{"/x":{}},"oauthAccount":{"emailAddress":"main@x"}}`)
	return dir
}

func put(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func get(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestSessionsAreSharedBothWaysAndLoginIsNot(t *testing.T) {
	h := fakeHome(t)
	must(t, create("work"))
	work := filepath.Join(h, ".ccx", "work")

	if got := get(t, filepath.Join(work, "projects", "p", "old.jsonl")); got != "old" {
		t.Errorf("work does not see main's session: %q", got)
	}
	put(t, filepath.Join(work, "projects", "p", "new.jsonl"), "new")
	if got := get(t, filepath.Join(h, ".claude", "projects", "p", "new.jsonl")); got != "new" {
		t.Errorf("main does not see work's session: %q", got)
	}
	if got := get(t, filepath.Join(work, "settings.json")); got != `{"cleanupPeriodDays":365}` {
		t.Errorf("settings not shared: %q", got)
	}
	if _, err := os.Lstat(filepath.Join(work, ".credentials.json")); err == nil {
		t.Error("login must not be shared")
	}
	if got := email("work"); got != "(not signed in)" {
		t.Errorf("account identity leaked: %q", got)
	}
	must(t, share(work)) // repeating is a no-op
}

func TestShareStateMergesServersAndKeepsAccount(t *testing.T) {
	h := fakeHome(t)
	must(t, create("work"))
	state := filepath.Join(h, ".ccx", "work", stateFile)
	put(t, state, `{"mcpServers":{"a":{"command":"stale"},"b":{"command":"own"}},"oauthAccount":{"emailAddress":"work@x"}}`)
	must(t, share(filepath.Dir(state)))

	var got struct {
		McpServers map[string]struct{ Command string }
	}
	must(t, json.Unmarshal([]byte(get(t, state)), &got))
	if got.McpServers["a"].Command != "main" || got.McpServers["b"].Command != "own" {
		t.Errorf("servers = %v", got.McpServers)
	}
	if email("work") != "work@x" {
		t.Errorf("account lost: %q", email("work"))
	}
}

func TestRealDataIsNeverReplaced(t *testing.T) {
	h := fakeHome(t)
	must(t, create("work"))
	for _, name := range []string{"projects", "settings.json"} {
		path := filepath.Join(h, ".ccx", "work", name)
		must(t, os.Remove(path))
		data := path
		if name == "projects" {
			data = filepath.Join(path, "mine")
		}
		put(t, data, "mine")
		if share(filepath.Join(h, ".ccx", "work")) == nil || remove("work") == nil {
			t.Errorf("%s: want an error for unshared data", name)
		}
		if get(t, data) != "mine" {
			t.Errorf("%s was replaced", name)
		}
		must(t, os.RemoveAll(path))
		must(t, share(filepath.Join(h, ".ccx", "work")))
	}
}

func TestRemoveAndRenameKeepSharedData(t *testing.T) {
	h := fakeHome(t)
	must(t, create("work"))
	must(t, rename("work", "job"))
	must(t, share(filepath.Join(h, ".ccx", "job")))
	must(t, remove("job"))
	if _, err := os.Stat(filepath.Join(h, ".ccx", "job")); err == nil {
		t.Error("account directory left behind")
	}
	if get(t, filepath.Join(h, ".claude", "projects", "p", "old.jsonl")) != "old" ||
		get(t, filepath.Join(h, ".claude", "settings.json")) == "" {
		t.Error("shared data was deleted")
	}
	if remove(mainAccount) == nil {
		t.Error("main must not be removable")
	}
}

func TestNames(t *testing.T) {
	fakeHome(t)
	for _, name := range []string{"", "..", "a/b", "main", "list", "-x"} {
		if create(name) == nil {
			t.Errorf("create(%q) succeeded", name)
		}
	}
}

func TestAccountEnv(t *testing.T) {
	plugins := pluginVar + "=" + filepath.Join(fakeHome(t), ".claude", "plugins")
	in := []string{"A=1", "CLAUDE_CONFIG_DIR=old", "ANTHROPIC_API_KEY=k"}
	if got := accountEnv(in, "work", "new"); !slices.Equal(got, []string{"A=1", plugins, "CLAUDE_CONFIG_DIR=new"}) {
		t.Errorf("work: %v", got)
	}
	if got := accountEnv(in, mainAccount, "x"); !slices.Equal(got, []string{"A=1", "ANTHROPIC_API_KEY=k"}) {
		t.Errorf("main: %v", got)
	}
}

func TestPinDoesNotWriteThroughLinks(t *testing.T) {
	h := fakeHome(t)
	settings := filepath.Join(h, ".claude", "settings.json")
	before := get(t, settings)
	t.Chdir(t.TempDir())
	must(t, os.Symlink(settings, pinFile))
	must(t, pin(mainAccount))
	if get(t, settings) != before {
		t.Error("pin overwrote the link's target")
	}
}

func TestPinStopsAtGitRoot(t *testing.T) {
	h := fakeHome(t)
	sub := filepath.Join(h, "repo", "sub")
	put(t, filepath.Join(h, pinFile), "outside")
	put(t, filepath.Join(h, "repo", ".git", "x"), "")
	must(t, os.MkdirAll(sub, 0o755))
	t.Chdir(sub)
	if got, err := pinned(); err != nil || got != "" {
		t.Errorf("pin leaked past the Git root: %q %v", got, err)
	}
	t.Chdir(filepath.Dir(sub))
	must(t, pin(mainAccount))
	t.Chdir(sub)
	if got, err := pinned(); err != nil || got != mainAccount {
		t.Errorf("pinned() = %q, %v", got, err)
	}
}
