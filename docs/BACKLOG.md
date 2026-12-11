# zuzu-site backlog

This file records the planned work for the site. Each item names the files
it touches, so that the work can start without finding the context again.

## How to refer to an item

Every item has an identifier of the form `W` followed by a number. Three
rules govern it:

1. Identifiers are append only. A new item takes the next unused number.
2. An identifier is never reused.
3. An identifier is never renumbered.

An item that is finished or abandoned keeps its heading and gains a status
in that heading, as in `## W1. Title: Done`, with the date and what was done.

## W1. Publish the site at zuzu.xoxo.sh: Done

Done on 2026-12-11. GitHub Pages serves the site from the workflow
`.github/workflows/check.yml`, with the custom domain `zuzu.xoxo.sh`. See
[DEPLOY.md](DEPLOY.md).

## W2. List zuzu where people look for it

Set the homepage of `xo/zuzu` on GitHub to `https://zuzu.xoxo.sh`, and add the
topics `go`, `golang`, `charts`, `vega`, `vega-lite`, `mermaid`, `graphviz`,
`svg` and `data-visualization`. Ask for zuzu in awesome-go, in the list of
integrations of Mermaid, and in the ecosystem page of Vega. Each needs a
maintainer, because each is a post outside this repository.

## W3. Tell the search engines about changes

Submit the sitemap to Google Search Console and Bing Webmaster Tools, and
send the address of each changed page to IndexNow after a release. Files:
`docs/DEPLOY.md`.

## W4. A smaller WebAssembly renderer

The renderer is 39 MB, and about 7.5 MB with brotli. A build with TinyGo, or
a renderer without the packs of icons, is smaller. Measure both. Files:
`cmd/wasm/main.go`, `scripts/prepare.mjs`.

## W5. A page for each example

Each example is now a card on the page of its language. A page of its own,
with its source as text, gives a search engine one address for each chart.
Files: `src/lib/directives.mjs`, `src/pages/`.

## W6. Precompressed files

The host compresses each file as it sends it. Files compressed at build time,
`.br` and `.gz` next to each file, save that work. Files:
`scripts/prepare.mjs`, `docs/DEPLOY.md`.

## W7. Show the SVG of a program inline

The guides show the images of their programs as committed PNG files. The SVG
of a program can show inline, so that its text uses the fonts of the site.
Files: `src/lib/directives.mjs`.
