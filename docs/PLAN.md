# The plan of the site

## What the site is for

The site shows what zuzu draws, and how to call it from Go. It has four
readers:

1. A Go programmer who searches for a way to draw a chart, a Mermaid diagram
   or a Graphviz graph without a browser or cgo.
2. A person who already uses Vega, Mermaid or Graphviz, and wants to see
   whether zuzu draws their spec.
3. A coding agent that writes code against zuzu.
4. A search engine or an AI search tool that answers "how do I render
   Mermaid in Go".

## The pages

| Group   | Pages                                                                       |
| ------- | --------------------------------------------------------------------------- |
| Home    | the logo, the install line, some examples, and the three calls              |
| Start   | install, and a first chart                                                  |
| Guides  | SVG and PNG, themes, the look drawn by hand, Mermaid, Graphviz, data, fonts |
| Gallery | an overview, and a page for each language                                   |
| Compare | zuzu next to vega.js, mermaid-cli, Graphviz and Matplotlib                  |
| Project | about, compatibility, and a page for coding agents                          |

## How the site is made easy to find

On 2026-12-11 the maintainer asked the flagship models what the site needs
so that people and AI tools find it. Gemini Pro and OpenAI Pro answered.
DeepSeek Pro failed with "Insufficient Balance". The two that answered agreed
on these points, and the site does each one:

1. The default images of the gallery are in the static HTML, so that a
   crawler sees them without JavaScript. The other schemes and the look drawn
   by hand are state in the query of the address, and the page keeps one
   canonical link (D5).
2. A sitemap, and a `robots.txt` that allows every crawler, AI crawlers too.
3. Structured data: `SoftwareSourceCode` and `WebSite` on the home page, and
   `TechArticle` and `BreadcrumbList` on the other pages.
4. An Open Graph image, `og.png`, drawn by zuzu.
5. Titles and descriptions in the words that people search for: "pure Go",
   "no cgo", "Mermaid", "Vega-Lite", "Graphviz", "SVG".
6. A compatibility page with numbers.
7. The address `zuzu.xoxo.sh`, a subdomain, which both called fine (D7).

They also named work outside this repository: the topics and the homepage
link of the GitHub repository, awesome-go, the integrations page of Mermaid,
the ecosystem page of Vega, Search Console, Bing and IndexNow, and posts on
Hacker News and Reddit. `docs/BACKLOG.md` holds them as W2 and W3.

## Open questions for the maintainers

1. Is a page for each example (W5) worth the size of the build?
2. Do the comparisons need more tools, such as ECharts, Plotly or D2?
3. Answered on 2026-12-25: 39 MB of WebAssembly, about 7.5 MB with brotli, is
   an acceptable download for the menus of the gallery, so W4 does not have
   to come first.
