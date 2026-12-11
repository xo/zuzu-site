// llms.txt: the index of the site for agents, with a link to the Markdown
// twin of each page. See https://llmstxt.org and src/lib/twins.ts.
import type { APIRoute } from "astro";
import { groups, pages, twinPath } from "../lib/twins";
import site from "../data/generated/site.json";

export const GET: APIRoute = async ({ site: url }) => {
  const base = url ?? new URL("https://zuzu.xoxo.sh");
  const all = await pages();
  const counts = site.fronts.map((f) => `${f.count} ${f.title}`).join(", ");
  const lines = [
    "# zuzu",
    "",
    `> zuzu (github.com/xo/zuzu) is a Go library that draws charts and diagrams in pure Go, with no cgo and no browser. It reads Vega and Vega-Lite specs (and Deneb specs), the DOT language of Graphviz, and the diagrams of Mermaid 12.3, and writes SVG or PNG. This site documents zuzu ${site.version}.`,
    "",
    "Each link below is the Markdown of a page. Each guide holds a complete Go program that compiles against the version above, and the image it writes. " +
      `The gallery holds ${site.examples} examples (${counts}), each with its source and the SVG that zuzu drew. ` +
      "The API reference is at https://pkg.go.dev/github.com/xo/zuzu. /llms-full.txt holds the guides and the project pages in one file.",
    "",
    "Install: `go get github.com/xo/zuzu`. The main calls: `zuzu.Parse(src)` reads any of the languages, `chart.SVG(ctx, w)` writes SVG, and `chart.Image(ctx)` returns an `*image.RGBA`.",
  ];
  for (const [label, dir] of groups) {
    const inGroup = all.filter((p) => p.id.startsWith(dir + "/"));
    if (inGroup.length === 0) continue;
    lines.push("", `## ${label}`, "");
    for (const p of inGroup) {
      const desc = p.data.description ? `: ${p.data.description}` : "";
      lines.push(`- [${p.data.title}](${new URL(twinPath(p), base)})${desc}`);
    }
  }
  return new Response(lines.join("\n") + "\n", {
    headers: { "Content-Type": "text/plain; charset=utf-8" },
  });
};
