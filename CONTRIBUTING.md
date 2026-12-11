# Contributing

## Setup

You need the Node.js of `.node-version` or later, pnpm 12.26.0, and the Go of `go.mod`.

```bash
pnpm install
pnpm run dev
```

The site uses pnpm only. `pnpm-lock.yaml` is the only lock file, and
`pnpm-workspace.yaml` holds the settings of pnpm.

`pnpm run dev` and `pnpm run build` first run `scripts/prepare.mjs`. It runs
`go run ./cmd/gen`, which draws the gallery and the comparisons in a few
seconds, and builds the WebAssembly renderer. Set `ZUZU_SITE_SKIP_GO=1` to
skip it when the files are already there.

## Change a page

Open the page in `src/content/docs/`. [docs/CONTENT.md](docs/CONTENT.md) says
how a page is written, and how to add a program, an example or a comparison.

## Before you open a pull request

```bash
bash scripts/precommit.sh
```

The last line says whether the change passes. The check runs gofmt,
`go vet`, `go test`, prettier, `astro check`, the build, and a check of the
built pages.

## Rules

- One pull request does one thing.
- A durable choice gets a decision in `docs/decisions/`.
- Known work goes in `docs/BACKLOG.md`, with the next `W` number.
- Never commit a password, a token, or the address of a private server.

## Agent skills

The repository carries two agent skills. A skill is a set of instructions that
a coding agent loads for a task. `simple-english` sets how prose is written,
and `go-pedantry` sets how Go is written. The standing rules in
[AGENTS.md](AGENTS.md) say when to load each.

`skills-lock.json` names the source of each skill. Codex and the other agents
read `.agents/skills/<name>`, and Claude Code reads `.claude/skills/<name>`.
To add a skill or to update one, run this in the repository root:

```bash
pnpm dlx skills@1.7.0 add AminBlg/SimpleEnglish --skill simple-english --agent codex claude-code --copy -y
```

```bash
pnpm dlx skills@1.7.0 add oborchers/fractional-cto --skill go-pedantry --agent codex claude-code --copy -y
```

Keep `--copy`. Without it, the command writes `.claude/skills/<name>` as a
symbolic link, which a Windows checkout writes as a text file.
`TestSkillsAreCopies` fails on a link, on a missing copy, and when the two
folders differ. See D1.
