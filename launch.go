package main

import (
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
)

const (
	configVar = "CLAUDE_CONFIG_DIR"
	pluginVar = "CLAUDE_CODE_PLUGIN_CACHE_DIR"
)

// loginVars override the login stored in an account.
var loginVars = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "CLAUDE_CODE_OAUTH_TOKEN"}

// launch runs argv against an account.
func launch(name string, argv []string) error {
	dir, err := configDir(name)
	if err != nil {
		return err
	}
	if name != mainAccount {
		if err := share(dir); err != nil {
			return err
		}
	}

	path, err := exec.LookPath(argv[0])
	if err != nil {
		return err
	}
	env := accountEnv(os.Environ(), name, dir)
	if runtime.GOOS != "windows" {
		return syscall.Exec(path, argv, env)
	}

	// Windows has no exec: stay as the parent and leave Ctrl+C to the child.
	// shortcut: arguments with & | < > ^ break when path is a .cmd shim (npm
	// installs); quote them through SysProcAttr.CmdLine if that is ever needed.
	signal.Notify(make(chan os.Signal, 1), os.Interrupt)
	cmd := exec.Command(path, argv[1:]...)
	cmd.Env = env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

// accountEnv sets the account's CLAUDE_CONFIG_DIR and drops inherited values
// that would select another login. main runs exactly like plain claude.
// An inherited pluginVar is kept, since main uses it too.
func accountEnv(environ []string, name, dir string) []string {
	env := make([]string, 0, len(environ)+2)
	hasPluginDir := false
	for _, kv := range environ {
		key, _, _ := strings.Cut(kv, "=")
		key = strings.ToUpper(key) // Windows names ignore case
		if key == configVar || name != mainAccount && slices.Contains(loginVars, key) {
			continue
		}
		hasPluginDir = hasPluginDir || key == pluginVar
		env = append(env, kv)
	}
	if name == mainAccount {
		return env
	}
	if !hasPluginDir {
		env = append(env, pluginVar+"="+filepath.Join(mainDir(), "plugins"))
	}
	return append(env, configVar+"="+dir)
}
