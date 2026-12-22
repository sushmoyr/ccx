# How-to guide

- [Add an account](#add-an-account)
- [Switch accounts mid-conversation](#switch-accounts-mid-conversation)
- [Check which account has room left](#check-which-account-has-room-left)
- [Use one account per project](#use-one-account-per-project)
- [Use two accounts at the same time](#use-two-accounts-at-the-same-time)
- [Add MCP servers, plugins and skills](#add-mcp-servers-plugins-and-skills)
- [Remove an account or uninstall ccx](#remove-an-account-or-uninstall-ccx)
- [What is shared](#what-is-shared)
- [Troubleshooting](#troubleshooting)

## Add an account

```
ccx create work
ccx login work
```

Names can use letters, numbers, `-` and `_`. Your normal `~/.claude` account is called `main` and needs no setup.

Check the result with `ccx list`, which shows the email behind each account.

## Switch accounts mid-conversation

1. Leave the current session with `/exit`.
2. In the same folder, continue with the other account:

   ```
   ccx work -c
   ```

`-c` picks up the latest conversation in the folder. To choose from a list, use `ccx work --resume`. To go back to your first account, use `ccx main -c`.

Claude may ask you to confirm the first time an account continues a conversation started by another. In scripts that use `claude -p`, add `--allow-account-switch`.

## Check which account has room left

```
ccx status
```

This shows how much of the 5-hour and 7-day limits each account has used, and when they reset. An account you have not used for a while shows "token expired" until you run it again.

## Use one account per project

```
cd ~/projects/client
ccx pin work
ccx
```

Plain `ccx` now uses `work` in this folder and the folders below it, up to the Git root. The choice is saved in a `.ccx-account` file; add it to `.gitignore` if you do not want to commit it. `ccx unpin`, run in the same folder, removes it.

## Use two accounts at the same time

Open two terminals:

```
ccx main      # terminal 1
ccx work      # terminal 2
```

Use a different conversation in each. To work from the same one in both, branch it:

```
ccx work -c --fork-session
```

## Add MCP servers, plugins and skills

**Plugins and skills** are shared. Install them from any account.

**User MCP servers** are copied from `main` each time an account starts, so add them there:

```
ccx main mcp add -s user <server> -- <command>
```

If a server needs a login, run `/mcp` once in each account. Removing a server from `main` does not remove it from accounts that already have it:

```
ccx work mcp remove -s user <server>
```

**Other tools** that respect `CLAUDE_CONFIG_DIR` can be run against an account:

```
ccx exec work -- <command>
```

## Remove an account or uninstall ccx

```
ccx remove work
```

This deletes the account's login and private files. Conversations and settings stay in `~/.claude`.

To uninstall, remove each account this way, then delete the `ccx` binary. Plain `claude` keeps working with everything you had.

## What is shared

Each account is a folder at `~/.ccx/<name>`, used as its `CLAUDE_CONFIG_DIR`. Shared items live once in `~/.claude` and are linked into it.

| | |
|---|---|
| Shared | conversations, prompt history, file checkpoints, tasks, plans, auto memory, settings, `CLAUDE.md`, rules, plugins, skills, commands, agents, hooks, output styles, workflows, themes, key bindings |
| Copied from `main` at each start | user MCP servers |
| Copied from `main` once, on creation | folder trust and other per-project state |
| Private | login, MCP logins, caches, background jobs |

Accounts other than `main` ignore `ANTHROPIC_API_KEY`, `ANTHROPIC_AUTH_TOKEN` and `CLAUDE_CODE_OAUTH_TOKEN` from your shell, so they always use their own login. The same keys inside `settings.json` apply to every account.

Skills synced from claude.ai belong to an account but land in the shared skills folder, so they can change when you switch.

## Troubleshooting

**`ccx: command not found`**
The install folder is not in your `PATH`. On Linux, add this to `~/.bashrc` or `~/.zshrc` and open a new terminal:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

**`"claude": executable file not found`**
Claude Code is not installed or not in your `PATH`. Check that `claude --version` works.

**"Windows needs Developer Mode for links"**
Turn it on under Settings > System > For developers, then run the command again.

**"... is real data, not a link to ..."**
Something replaced a shared link with a real file or folder. ccx stops rather than overwrite it. Move anything you want to keep into the `~/.claude` path it names, delete the original, and run ccx again.

**`ccx status` shows "usage unavailable"**
The usage numbers come from an undocumented Anthropic endpoint, which can be busy or change. The other commands do not depend on it.

**Arguments with `&`, `|`, `<`, `>` or `^` break on Windows**
This happens when Claude Code was installed with npm, which runs it through `claude.cmd`. The native `claude.exe` install is not affected.

**Windows and WSL show different accounts**
They have separate home folders, so each has its own accounts and sessions.
