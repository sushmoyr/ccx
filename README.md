# ccx

Use several Claude Code accounts on one machine, with one shared set of sessions. For Linux and Windows.

When one account hits its limit, exit and carry on with the same conversation on another:

```
ccx work -c
```

- **Shared sessions.** Conversations, memory, settings, plugins and skills are the same in every account.
- **Separate logins.** Each account keeps its own sign-in, and different terminals can use different accounts at once.
- **Your setup stays put.** `~/.claude` remains the single source, and plain `claude` keeps working as before.
- **One small binary.** No runtime dependencies besides Claude Code.

## Install

You need [Claude Code](https://code.claude.com/docs/en/setup) installed first.

**Linux** (x86-64 and ARM64)

```bash
curl -fsSL https://raw.githubusercontent.com/sushmoyr/ccx/main/install.sh | sh
```

**Windows** (PowerShell)

Turn on Developer Mode first, so ccx can create links without admin rights: Settings > System > For developers.

```powershell
irm https://raw.githubusercontent.com/sushmoyr/ccx/main/install.ps1 | iex
```

Both scripts verify the download's checksum and install to `~/.local/bin`. Set `CCX_INSTALL_DIR` to use another folder. Run the same command again to update.

**With Go 1.24+**

```
go install github.com/sushmoyr/ccx@latest
```

You can also download a binary from the [releases page](https://github.com/sushmoyr/ccx/releases/latest).

## Quick start

```
ccx create work     # add an account
ccx login work      # sign in once
ccx work            # run Claude with it
ccx status          # see the usage limits of every account
```

Your existing `~/.claude` account is always available as `main`.

## Commands

| Command | What it does |
|---|---|
| `ccx create <name>` | Add an account |
| `ccx login <name>` | Sign in to an account |
| `ccx <name> [args...]` | Run Claude with an account; all Claude arguments work |
| `ccx` | Run Claude with the account pinned to this folder |
| `ccx list` | Show accounts |
| `ccx status` | Show the usage limits of every account |
| `ccx exec <name> -- <command>` | Run any command against an account |
| `ccx pin <name>`, `ccx unpin` | Choose the account for this folder |
| `ccx rename <old> <new>` | Rename an account |
| `ccx remove <name>` | Delete an account's login and private files; shared sessions are kept |

See the **[how-to guide](docs/guide.md)** for everyday tasks, what is shared, and troubleshooting.

## Good to know

- Do not open the same conversation in two accounts at once, because messages can get lost. Add `--fork-session` to branch it instead.
- Continuing a conversation sends its history to the account you switch to. Keep that in mind with work and personal accounts.
- Sessions are shared between accounts on one machine, not between machines.

ccx is an unofficial tool and is not affiliated with Anthropic.

## License

[MIT](LICENSE)
