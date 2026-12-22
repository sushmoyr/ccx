package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	mainAccount = "main"
	pinFile     = ".ccx-account"
	stateFile   = ".claude.json"
)

var namePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func home() string {
	dir, err := os.UserHomeDir()
	if err != nil {
		panic(err) // no home directory: nothing here can work
	}
	return dir
}

func mainDir() string     { return filepath.Join(home(), ".claude") }
func accountsDir() string { return filepath.Join(home(), ".ccx") }

// configDir returns the Claude config directory of an existing account.
func configDir(name string) (string, error) {
	if name == mainAccount {
		return mainDir(), nil
	}
	if !namePattern.MatchString(name) {
		return "", fmt.Errorf("unknown command or account %q (see ccx help)", name)
	}
	dir := filepath.Join(accountsDir(), name)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("no account %q: run ccx create %s", name, name)
	} else if err != nil {
		return "", err
	}
	return dir, nil
}

// statePath returns the account's .claude.json, which for main sits beside ~/.claude.
func statePath(name, dir string) string {
	if name == mainAccount {
		return filepath.Join(home(), stateFile)
	}
	return filepath.Join(dir, stateFile)
}

// newDir validates a new account name and returns its (not yet existing) directory.
func newDir(name string) (string, error) {
	if !namePattern.MatchString(name) {
		return "", fmt.Errorf("invalid name %q: use letters, numbers, - and _", name)
	}
	if _, reserved := commands[name]; reserved || name == mainAccount {
		return "", fmt.Errorf("%q is reserved, pick another name", name)
	}
	dir := filepath.Join(accountsDir(), name)
	if _, err := os.Lstat(dir); err == nil {
		return "", fmt.Errorf("account %q already exists", name)
	}
	return dir, nil
}

func create(name string) error {
	dir, err := newDir(name)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	return share(dir)
}

func rename(old, name string) error {
	if old == mainAccount {
		return errors.New("main is your ~/.claude and cannot be renamed")
	}
	from, err := configDir(old)
	if err != nil {
		return err
	}
	to, err := newDir(name)
	if err != nil {
		return err
	}
	return os.Rename(from, to)
}

func remove(name string) error {
	if name == mainAccount {
		return errors.New("main is your ~/.claude and cannot be removed")
	}
	dir, err := configDir(name)
	if err != nil {
		return err
	}
	// Unlink everything shared first, so the recursive delete below can never
	// reach ~/.claude.
	for _, item := range slices.Concat(sharedDirs, sharedFiles) {
		path := filepath.Join(dir, item)
		if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
			continue
		}
		if !isLink(path) {
			return fmt.Errorf("%s holds data that is not shared: move it away first", path)
		}
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	return os.RemoveAll(dir)
}

// accounts returns main followed by the created accounts in name order.
func accounts() ([]string, error) {
	entries, err := os.ReadDir(accountsDir())
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	names := []string{mainAccount}
	for _, e := range entries {
		if e.IsDir() && namePattern.MatchString(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func list() error {
	names, err := accounts()
	if err != nil {
		return err
	}
	for _, name := range names {
		fmt.Printf("%-16s %s\n", name, email(name))
	}
	return nil
}

func email(name string) string {
	var state struct {
		OauthAccount struct {
			EmailAddress string `json:"emailAddress"`
		} `json:"oauthAccount"`
	}
	dir, err := configDir(name)
	if err != nil {
		return err.Error()
	}
	data, err := os.ReadFile(statePath(name, dir))
	if errors.Is(err, os.ErrNotExist) {
		return "(not signed in)"
	}
	if err == nil {
		err = json.Unmarshal(data, &state)
	}
	if err != nil {
		return "(unreadable: " + err.Error() + ")"
	}
	if state.OauthAccount.EmailAddress == "" {
		return "(not signed in)"
	}
	return state.OauthAccount.EmailAddress
}

func pin(name string) error {
	if _, err := configDir(name); err != nil {
		return err
	}
	// A cloned repo could ship the pin as a symlink to one of your files.
	if err := os.Remove(pinFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return os.WriteFile(pinFile, []byte(name+"\n"), 0o644)
}

// pinned returns the account pinned to the current folder or the nearest
// parent up to the Git root, or "".
func pinned() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		data, err := os.ReadFile(filepath.Join(dir, pinFile))
		if err == nil {
			return strings.TrimSpace(string(data)), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		_, gitErr := os.Stat(filepath.Join(dir, ".git"))
		parent := filepath.Dir(dir)
		if gitErr == nil || parent == dir {
			return "", nil
		}
		dir = parent
	}
}
