# AGENTS.md

## Language

Write everything that lands in the repository in English: commit messages, pull request titles and descriptions, branch names, code comments, test names, and tracked documents. Reply to the user in the language they write in.

## Documents

Track only rules, procedures, and ADRs in git. Rules live in this file, ADRs in `docs/adr/`. Put specs and other design documents in `.docs/` (gitignored); feature specs go in `.docs/spec/<feature>.md`.

An ADR covers one topic in one file and always states the current decision, so there is never an old one to rule out. It says what was decided and why, and briefly what was rejected and why. When the decision changes, rewrite the file and add the commit hash of the version it replaces.

## Commits

Use Conventional Commits: `<type>: <summary>`, where `<type>` is one of `feat`, `fix`, `security`, `release`, `docs`, `refactor`, `test`, `chore`. Write the summary in lowercase imperative mood (`feat: add suru promote command`). Use the body to explain why the change was made. The type decides the next version (see Releases), so pick it by what someone using suru would notice.

## Pull requests

A person has to read these changes, because a mistake in them cannot be undone or hides other mistakes:

| Change | Files |
|---|---|
| Format of the user's database | `internal/model/`, `internal/cli/db.go`, `internal/cli/testdata/databases/` |
| What an AI client can do to the tasks | `internal/cli/mcp.go`, `internal/cli/mcp_result.go` |
| What runs on the user's machine at install | `install.sh` |
| What a release contains and who can make one | `.goreleaser.yaml`, `.github/workflows/release.yml`, `scripts/next-version` |
| Where the website is published | `web/wrangler.jsonc`, `.github/workflows/web.yml` |
| The checks themselves | `scripts/check`, `.golangci.yml`, `.claude/`, the other workflows |

Start the description of such a pull request with `**Needs a careful read:**`, the files, and what was checked in them. An agent never merges one.

Keep a pull request under about 800 changed lines, not counting `go.sum` and `flake.lock`. Split a larger one.

## Releases

Merging into main publishes a release when the commits since the last `vX.Y.Z` tag call for one, and a published version cannot be taken back. So only a person merges into main. `scripts/next-version` prints the version a merge would publish. It applies the largest bump among the commits, once:

| Commit | Version |
|---|---|
| `!` after the type, or a `BREAKING CHANGE:` footer | major, also in 0.x |
| `release:` | major, without a breaking change (0.x to 1.0.0). Only when the user decides to |
| `feat:` | minor |
| `fix:`, `security:` | patch |
| any other type | no release |

Only commits that change what ships count: `main.go`, `internal/`, `go.mod`, `go.sum` and `.goreleaser.yaml`. Use `chore:` for CI, scripts and the flake.

The workflow makes the tag when it publishes. A person can also push a `v*` tag on a commit in main to publish that version, such as `v1.0.0-rc1`. The GoReleaser version is the same in `ci.yml` and `release.yml`, so the snapshot job tries the one that releases.

## Website

`web/` holds the site, and merging a change to it into main publishes it (`web/README.md`). It never causes a release of suru, so merge it after the release it describes.

## Naming

A task's state is a noun and an operation on it is a verb, so the two vocabularies never compete:

| Kind | Form | Names |
|---|---|---|
| State: list section, table, config key, `list` flag | noun | `focus`, `backlog`, `done` |
| Group of states | noun | `open` (focus and backlog: every task `list` numbers) |
| Operation: command | verb | `promote` (backlog to focus), `demote` (focus to backlog), `complete` (focus to done) |
| Time an operation happened: column | verb in past tense + `_at` | `promoted_at`, `completed_at` |

Name a table after its state alone, without a `_tasks` suffix. A new state or operation follows the same split.

## Database format

Every command opens the user's existing database, so a change to `internal/model` or `internal/cli/db.go` must keep the tasks and settings in every format so far. `internal/cli/testdata/databases/` holds one file per format, numbered in order, and the tests open each of them.

A pull request that changes the format adds the new format as the next file, with the same tasks and settings. Never edit or remove an existing file: it is the format someone's database still has.

## Pure core

A command's logic lives in its own file in `internal/cli`, next to the command, so reading a command needs no jump to another package. Only a function that takes a `*gorm.DB` or an `Env` may touch the DB or print. Every other function is pure, takes data and returns data, and gets a test that needs no DB.

`internal/view` builds the text a command shows and the command writes it. The exceptions are `view.Celebrate` and `view.Burn`, which animate straight onto the writer they are given.

`.golangci.yml` checks the parts a linter can see: `internal/config`, `internal/model` and `internal/view` do not import gorm, and nothing in `internal` but the editor reads the clock, the environment or the terminal directly. Whether a function in `internal/cli` is pure is still for the reader to check.

## Trying it by hand

Always run suru through `scripts/dev`, as in `scripts/dev add "Task A"`. It builds from source and keeps its tasks in `.dev/` (gitignored), so they stay from one run to the next. Delete `.dev/` to start over.

`go run .`, an installed `suru`, and the `surukoto` MCP tools (`suru` where the server was registered under that name) all open the user's own tasks, and `complete` cannot be undone. `.claude/settings.json` makes Claude Code ask before it uses them.

## Tests first

Before implementing a feature, turn each acceptance criterion in its spec into a failing test. Write the implementation until the test passes. Commit only when `scripts/check` passes.

`scripts/check` is the one list of checks: CI runs it, and Claude Code runs it before it finishes (`.claude/hooks/`). Add a new check there, not only to CI.
