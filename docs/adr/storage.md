# Store everything in SQLite

## Decision

suru keeps all tasks and settings in one SQLite database, at `$XDG_DATA_HOME/surukoto/surukoto.db` or `~/.local/share/surukoto/surukoto.db`. There is no other file to edit or to keep in step.

The driver needs no cgo (`github.com/glebarez/sqlite`), so releases build for every platform with `CGO_ENABLED=0`.

## Why

suru should be usable without thinking about file paths, and simple enough for a lazy person to keep using. One database in a fixed place needs no setup. A transaction also lets several commands run at once, including the MCP server, without losing a task.

## Rejected

**Markdown as the source of truth, with SQLite for history.** This was the first design. Most of its machinery existed only to keep the two consistent: a `suru sync` command, writes to both with a rollback on failure, and a `SURUKOTO_FILE_PATH` variable that `suru init` added to the shell config.

**An environment variable of our own for the database path.** `XDG_DATA_HOME` already moves it, and tests pass the path in directly.

**A SQLite driver that needs cgo (`mattn/go-sqlite3`).** It needs a C toolchain for every platform we release for.

## Consequences

- Tasks cannot be edited in a text editor as a file. `suru add` and `suru edit` open `$EDITOR` instead
- The database holds the only copy of the user's tasks, so a change to its format must keep them
