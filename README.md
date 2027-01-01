<div align="center">

<img src=".github/logo.svg" alt="The surukoto icon" width="96" height="96">

# surukoto

**Decide what not to do.**

A small, open-source todo CLI with a WIP limit, for macOS and Linux. Three tasks at a time, no more, so what you need to do now is clear.

[![Latest release](https://img.shields.io/github/v/release/hrkmtsmt/surukoto?label=release)](https://github.com/hrkmtsmt/surukoto/releases/latest)
[![CI](https://github.com/hrkmtsmt/surukoto/actions/workflows/ci.yml/badge.svg)](https://github.com/hrkmtsmt/surukoto/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-green)](LICENSE)

</div>

```bash
brew install --cask hrkmtsmt/tap/surukoto
```

```
$ suru promote 4
Your hands are full! FOCUS is 3/3. Complete or demote one first.

$ suru complete 1
Congratulations!  ✓ Write the report

$ suru list
┌ FOCUS  ━━─ 2/3
│  1  Send the invoice
│  2  Reply to Aki

┌ BACKLOG  2
│  3  Tidy the desk
│  4  Book the dentist
```

## Why surukoto

You can have only three tasks in FOCUS. So before you pick one, you have to think: what do I need to do now, and what can I leave undone? surukoto doesn’t rank your tasks. You decide.

- **Full means full.** At the limit, you can’t pick another until one place opens.
- **Choose not to.** Leave what can wait in BACKLOG, and delete what you don’t need to do.
- **Put what matters first.** `--top` makes a task number 1. What the order means is up to you.
- **Change the limit.** It starts at three. Make it one, or 0 for no limit.
- **Fireworks, every time.** Even the small tasks count.
- **The same limit for your AI.** Claude Code and other MCP clients can read, add and move tasks.
- **Nothing to set up.** No init and no file to keep track of: the same list from any folder.

It has no due dates, reminders, priorities, tags, projects or sync.

## Usage

```
BACKLOG → promote → FOCUS → complete → DONE
        ← demote ←
```

| Command | What it does |
| --- | --- |
| `suru add "Write the report"` | Add a task to BACKLOG. Without a title, it opens `$EDITOR` |
| `suru list` | Show FOCUS and BACKLOG |
| `suru list --done` | Show done tasks, newest first |
| `suru promote 3 4` | Move tasks to FOCUS |
| `suru promote --top 3` | Move a task to the top of FOCUS, so it becomes task 1 |
| `suru demote 1` | Move a task back to BACKLOG |
| `suru complete 1` | Finish a task in FOCUS. This cannot be undone |
| `suru edit 2 "New title"` | Change a title |
| `suru delete 2` | Delete a task, after asking |
| `suru config focus.limit 1` | Change how many tasks fit in FOCUS. It is 3 by default, and 0 means no limit |

The numbers are the ones `suru list` shows.

## Install

### Homebrew (macOS, Linux)

```bash
brew install --cask hrkmtsmt/tap/surukoto
```

To update, run `brew upgrade --cask surukoto`.

### Nix (macOS on Apple silicon, Linux)

```bash
nix profile add github:hrkmtsmt/surukoto
```

This builds the latest commit from source, and needs the `nix-command` and `flakes` experimental features. To update, run `nix profile upgrade surukoto`.

### Install script (macOS, Linux)

```bash
curl -fsSL https://raw.githubusercontent.com/hrkmtsmt/surukoto/main/install.sh | sh
```

This puts `suru` in `~/.local/bin`. Set `SURUKOTO_INSTALL_DIR` to choose another directory:

```bash
curl -fsSL https://raw.githubusercontent.com/hrkmtsmt/surukoto/main/install.sh | SURUKOTO_INSTALL_DIR=/path/to/bin sh
```

Run the same command again to update.

### Linux packages

Download the `.deb` or `.rpm` for your CPU from [GitHub Releases](https://github.com/hrkmtsmt/surukoto/releases/latest).

## Use it from an AI client

`suru mcp` lets AI clients read and move your tasks over MCP. To add it to Claude Code:

```bash
claude mcp add --transport stdio --scope user surukoto -- suru mcp
```

Deleting tasks and changing settings stay in the terminal.

An AI client sends the tasks it reads to its own service.

## Your data

Tasks are kept in one SQLite file, `~/.local/share/surukoto/surukoto.db`, or under `$XDG_DATA_HOME` if it is set. surukoto itself sends nothing anywhere.

## License

[MIT](LICENSE)

<div align="center">
<sub>surukoto (すること) is Japanese for “things to do”. suru (する) is “do”.</sub>
</div>
