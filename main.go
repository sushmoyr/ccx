// ccx runs several Claude Code accounts on one machine with shared sessions.
package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
)

const usage = `ccx - several Claude Code accounts, one shared set of sessions

  ccx create <name>              add an account (then: ccx login <name>)
  ccx login <name>               sign in to an account
  ccx <name> [claude args...]    run Claude with an account, e.g. ccx work -c
  ccx                            run Claude with the account pinned to this folder
  ccx list                       show accounts
  ccx status                     show usage limits of every account
  ccx exec <name> -- <command>   run any command with CLAUDE_CONFIG_DIR set
  ccx pin <name> | ccx unpin     choose the account for this folder
  ccx rename <old> <new>
  ccx remove <name>              delete an account's login; sessions are kept

"main" is your normal ~/.claude account. It always exists.
`

func main() {
	err := run(os.Args[1:])
	if err == nil {
		return
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		os.Exit(exit.ExitCode())
	}
	fmt.Fprintln(os.Stderr, "ccx:", err)
	os.Exit(1)
}

// commands maps each subcommand to its exact argument count (-1: any).
var commands = map[string]int{
	"create": 1, "login": 1, "list": 0, "status": 0, "exec": -1,
	"pin": 1, "unpin": 0, "rename": 2, "remove": 1, "help": 0,
}

func run(args []string) error {
	if len(args) == 0 {
		name, err := pinned()
		if err != nil {
			return err
		}
		if name == "" {
			fmt.Print(usage)
			return nil
		}
		return launch(name, []string{"claude"})
	}

	cmd, rest := args[0], args[1:]
	if cmd == "-h" || cmd == "--help" {
		cmd = "help"
	}
	want, ok := commands[cmd]
	if !ok {
		return launch(cmd, append([]string{"claude"}, dropDashes(rest)...))
	}
	if want >= 0 && len(rest) != want {
		return fmt.Errorf("%s takes %d argument(s), got %d (see ccx help)", cmd, want, len(rest))
	}

	switch cmd {
	case "create":
		if err := create(rest[0]); err != nil {
			return err
		}
		fmt.Printf("Created %q. Sign in with: ccx login %s\n", rest[0], rest[0])
		return nil
	case "login":
		return launch(rest[0], []string{"claude", "auth", "login"})
	case "list":
		return list()
	case "status":
		return status()
	case "exec":
		if len(rest) == 0 || len(dropDashes(rest[1:])) == 0 {
			return errors.New("usage: ccx exec <name> -- <command> [args...]")
		}
		return launch(rest[0], dropDashes(rest[1:]))
	case "pin":
		return pin(rest[0])
	case "unpin":
		return os.Remove(pinFile)
	case "rename":
		return rename(rest[0], rest[1])
	case "remove":
		return remove(rest[0])
	}
	fmt.Print(usage)
	return nil
}

func dropDashes(args []string) []string {
	if len(args) > 0 && args[0] == "--" {
		return args[1:]
	}
	return args
}
