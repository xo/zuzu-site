# Writing the content of the site

This document says how a page is written, and how to add a program, an
example or a comparison.

## Pages

A page is a Markdown file in `src/content/docs/`. Its folder is its group in
the sidebar: `start`, `guides`, `gallery`, `compare` or `project`. A new
folder also needs a group in the sidebar in `astro.config.mjs` and a group in
`src/lib/twins.ts`.

Each page has a `title` and a `description` in its front matter. The
description is the summary that a search engine shows, so it names what the
page does in the words that a reader searches for, such as "Mermaid", "Go"
and "SVG".

## Directives

A directive is a line that starts with `::`. `src/lib/directives.mjs` writes
its HTML for the page and its Markdown for the twin.

| Directive                     | What it shows                                                 |
| ----------------------------- | ------------------------------------------------------------- |
| `::program{name="svg"}`       | the files of `programs/svg/` and the images that it writes    |
| `::gallery{front="mermaid"}`  | every example of one language, with the menus                 |
| `::fronts`                    | a table of the languages, with the number of examples of each |
| `::showcase{items="a/b c/d"}` | some examples by their language and their name                |
| `::compare`                   | every comparison of `compare/`                                |
| `::schemes`                   | the color schemes of zuzu, with their first five colors       |

The name of an example is its language and its slug, as in
`vega-lite/geo_choropleth`. `src/data/generated/gallery.json` lists every
slug after a build.

## Programs

A program is a folder of `programs/` with a `main.go` that writes its images
in its working folder. `programs/programs_test.go` builds and runs each one
in a temporary folder, and compares each image with the committed image of
the same name. After a change to a program or to the version of zuzu, write
the images again:

```bash
GOWORK=off go test ./programs/ -update
```

The images of a PNG are the same only on one architecture. The test skips on
an architecture other than amd64.

## Examples

`examples/` is a copy of the test corpus of zuzu. Do not edit it. To update
it, check out the tag of zuzu that `go.mod` names, and run:

```bash
GOWORK=off go run ./cmd/sync -zuzu ~/src/go/src/github.com/xo/zuzu
```

`internal/gallery` reads the examples, gives each one a group and a title,
and draws it. An example whose source holds an emoji draws in the browser
from its static image only, because the WebAssembly renderer has no emoji
font.

### The showcase

`showcase/` holds the examples that this repository writes: diagrams of
Mermaid and of DOT that show a real subject. They open the pages of their
languages. To add one, write `showcase/mermaid/<slug>.mmd` or
`showcase/dot/<slug>.dot`. Start it with two comments, `%%` in Mermaid and
`//` in DOT:

```text
%% title: A CI pipeline
%% description: A flowchart with subgraphs and a decision.
```

An image less than 900 pixels wide stays readable in its card.
`internal/gallery` tests that zuzu reads each source with no issue.

### Highlights and groups

A page opens with the group "Highlights". The table `highlights` of
`internal/gallery/groups.go` names its examples in order, and gives a title
to each one of the corpus. The same file holds the groups of Vega and of
Graphviz. After an update of `examples/`, a test names each example that is
in no group.

## Comparisons

A comparison is a folder of `compare/` with these files:

- `item.json`: the title, the summary, the other program and its version,
  the command that drew the original, and the names of the sources.
- The source that zuzu reads, as `source` names it.
- For a tool with a source of its own, such as Matplotlib, that source, as
  `toolSource` names it.
- `original.svg`: the image of the other program.

The field `draw` of `item.json` says how `scripts/originals.mjs` draws
`original.svg`: `dot`, `mmdc`, `vega`, `vegalite`, or `copy` for an image
that it does not draw. The script needs Graphviz, mermaid-cli, and a checkout
of zuzu with `npm install` done in `test/oracle`:

```bash
ZUZU=~/src/go/src/github.com/xo/zuzu node scripts/originals.mjs
```

The images of Matplotlib come from `docs/survey/static/` of zuzu, which
`docs/survey/gen-static.py` drew with Matplotlib 3.11.2. Each `plot.py` here
holds the same calls, on the data files of `examples/data/`.

`cmd/gen` draws the image of zuzu in the light and the dark mode. The source
reads its data from `examples/`, as in the gallery.
