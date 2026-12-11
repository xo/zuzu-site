# D1. Every xo repository is set up for coding agents the same way

Status: Decided.

The repository root holds four documents: `README.md` for a person,
`AGENTS.md` for the rules of every coding agent, `CLAUDE.md` with the one line
`@AGENTS.md`, and `CONTRIBUTING.md`. Every other document is under `docs/`,
and every decision is a file of `docs/decisions/`. The skills `simple-english`
and `go-pedantry` are committed as copies in `.agents/skills/` and
`.claude/skills/`, as in zuzu and chromedp-site. `internal/repo` tests each
of these rules.
