# zuzu-site

The site of [zuzu](https://github.com/xo/zuzu), a Go library that draws charts
and diagrams from Vega, Vega-Lite, Mermaid and Graphviz DOT, with no cgo and
no browser. The site is at https://zuzu.xoxo.sh.

The site has these parts:

- Guides, each built around a Go program in `programs/`, which a test runs
  against the zuzu of `go.mod`.
- A gallery of 908 examples, most of them the test corpus of zuzu, drawn by
  zuzu in any color scheme and either look, next to each other if you want.
- A page that compares zuzu with vega.js, mermaid-cli, Graphviz and
  Matplotlib, with both sources and both images.
- A Markdown twin of each page, `/llms.txt` and `/llms-full.txt`, for coding
  agents.

```bash
pnpm install
pnpm run dev
```

The build needs Go and Node.js. [CONTRIBUTING.md](CONTRIBUTING.md) says how
to set up and check a change, and [AGENTS.md](AGENTS.md) holds the rules for
coding agents.

The site is under the MIT license. The examples in `examples/` keep the
licenses of their sources, which are next to them.
