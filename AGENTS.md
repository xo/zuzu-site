# Rules for agents working on zuzu-site

This repository is the site of zuzu, at `https://zuzu.xoxo.sh`. It is a
static site built with Astro and Starlight. Its pages are Markdown files in
this repository. Its gallery and its comparisons are drawn by zuzu, at the
version that `go.mod` names, when the site builds. This file holds the rules
that an agent can break without noticing. The reasons are in the documents
listed below.

## Standing rules

These hold in every `xo` repository, for every coding agent (D1).

1. Stage changes for review. Commit and push only when a maintainer says so.
2. Load the `simple-english` skill before you write any text that a person
   reads: a page of the site, a document, a code comment, an error message or
   a commit message. Follow it for that text.
3. Load the `go-pedantry` skill before you write or review Go code. Follow it
   where it does not conflict with a rule in this file. A rule here wins.

`CLAUDE.md` holds one line that imports this file, so that Claude Code and
every other agent read the same rules. Edit this file, not that one.

## Which document to read

| Task                                                              | Document                                             |
| ----------------------------------------------------------------- | ---------------------------------------------------- |
| Writing or changing a page, an example, a comparison or a program | [docs/CONTENT.md](docs/CONTENT.md)                   |
| Building and publishing the site                                  | [docs/DEPLOY.md](docs/DEPLOY.md)                     |
| The plan of the site, and the questions open for the maintainers  | [docs/PLAN.md](docs/PLAN.md)                         |
| Planned work, and how to cite it                                  | [docs/BACKLOG.md](docs/BACKLOG.md)                   |
| Why something is the way it is                                    | [docs/decisions/README.md](docs/decisions/README.md) |
| Setting up, checking a change, and the agent skills               | [CONTRIBUTING.md](CONTRIBUTING.md)                   |
| What the repository is, for a person                              | [README.md](README.md)                               |

A document that is not in this table does not exist. If you find one, either
add a row for it or delete it.

## Hard rules

1. Do not edit generated files. `scripts/prepare.mjs` runs `go run ./cmd/gen`
   and builds `cmd/wasm` before each build. They make `public/gallery/`,
   `public/examples/`, `public/compare/`, `public/programs/`, `public/wasm/`,
   `public/og.png` and `src/data/generated/`. None of them is committed.
   Change the source, then make the files again.

2. `examples/` is a copy of the test corpus of zuzu, made by
   `go run ./cmd/sync -zuzu <checkout>`. Do not edit a file in it. Its file
   `SOURCE` names the tag of zuzu, and it must match the version of zuzu in
   `go.mod`. `cmd/gen` stops when the two differ.

   The examples that this repository writes are in `showcase/`.

3. A page is a `.md` file, never `.mdx`. Anything that is more than Markdown
   is a directive: `::program`, `::gallery`, `::fronts`, `::showcase`,
   `::compare` or `::schemes`. A directive is in `src/lib/directives.mjs`,
   which writes both its HTML and its Markdown twin (D4).

4. A page never holds a copy of the code of a program. `::program` reads the
   files of `programs/`. Every program must build and run with the zuzu of
   `go.mod`, and `programs/programs_test.go` checks that its output matches
   the committed images. Check a name of the API with `go doc` before you
   write it in a page, and compile a snippet before you show it.

5. The `original.svg` of a comparison is committed, because the build has no
   Graphviz, mermaid-cli or vega.js. `scripts/originals.mjs` draws it again.
   Each `item.json` names the program and the version that drew it.

6. The pages load nothing from another host: no font, no script, no style,
   no image and no analytics. `scripts/check-dist.mjs` checks the built
   pages (D3).

7. The repository root holds four documents: `README.md`, `AGENTS.md`,
   `CLAUDE.md` and `CONTRIBUTING.md`. Every other document goes under
   `docs/`. See D1.

8. Backlog identifiers are append only. Never reuse a `W` number and never
   renumber one. See the rules at the top of `docs/BACKLOG.md`.

9. The site uses pnpm only. Never run npm or npx in it, and never commit
   `package-lock.json`. Versions are exact (`saveExact` in
   `pnpm-workspace.yaml`), and `pnpm-lock.yaml` is committed.

## Writing

The pages and the documents are written in plain English. Short sentences,
active voice, no semicolons, and no em dashes. State the fact rather than its
importance. Use the words of zuzu: a "spec" is the source that zuzu reads, a
"mode" is light or dark, a "scheme" is a set of colors, and a "look" is the
standard look or the look drawn by hand.

Do not name a maintainer in a page, a document or a comment. Write "the
maintainer" for a decision that was made, with its date, and "a maintainer"
for a rule or for something still to decide.

## The local check

```bash
bash scripts/precommit.sh
```

It runs gofmt, `go vet`, `go test`, prettier, `astro check`, the build, and a
check of the built pages, and prints one verdict on its last line.

`go.mod` sits next to `node_modules`, which can hold Go files. Name the Go
packages, `./cmd/...`, `./internal/...` and `./programs/...`, and never
`./...`. Run Go with `GOWORK=off`, so that a `go.work` of a parent folder
does not change the version of zuzu.

## Sibling repositories

| Repository | What it holds                                                   |
| ---------- | --------------------------------------------------------------- |
| `xo/zuzu`  | the library that the site shows. `go.mod` pins its release      |
| `xo/okage` | the renderer of zuzu, which `cmd/gen` uses for the social image |

Do not change a sibling repository from here. If zuzu must change for a
page, add an item to `docs/BACKLOG.md` here and tell a maintainer.
