# surukoto

surukoto is simple todo CLI.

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

## MCP

`suru mcp` lets AI clients read and move your tasks over MCP. To add it to Claude Code:

```bash
claude mcp add --transport stdio --scope user surukoto -- suru mcp
```

Deleting tasks and changing settings stay in the terminal.
