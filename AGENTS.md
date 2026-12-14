# AGENTS.md

## Language

Write everything that lands in the repository in English: commit messages, pull request titles and descriptions, branch names, code comments, test names, and tracked documents. Reply to the user in the language they write in.

## Documents

Track only rules, procedures, and ADRs in git. Rules live in this file, ADRs in `docs/adr/`. Put specs and other design documents in `.docs/` (gitignored); feature specs go in `.docs/spec/<feature>.md`.

## Commits

Use Conventional Commits: `<type>: <summary>`, where `<type>` is one of `feat`, `fix`, `docs`, `refactor`, `test`, `chore`. Write the summary in lowercase imperative mood (`feat: add suru promote command`). Use the body to explain why the change was made.

## Tests first

Before implementing a feature, turn each acceptance criterion in its spec into a failing test. Write the implementation until the test passes. Commit only when `go test ./...` passes.
