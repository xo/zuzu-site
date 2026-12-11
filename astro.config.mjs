// @ts-check
import { defineConfig } from "astro/config";
import { satteri } from "@astrojs/markdown-satteri";
import starlight from "@astrojs/starlight";
import starlightLinksValidator from "starlight-links-validator";
import { directives } from "./src/lib/directives.mjs";

// SITE_URL is the address that the build is published at (D7).
const site = process.env.SITE_URL ?? "https://zuzu.xoxo.sh";

export default defineConfig({
  site,
  trailingSlash: "ignore",
  output: "static",
  build: { format: "directory" },
  markdown: { processor: satteri({ mdastPlugins: [directives()] }) },
  integrations: [
    starlight({
      title: "zuzu",
      description:
        "zuzu draws charts and diagrams in pure Go, with no cgo and no browser. It reads Vega, Vega-Lite, Mermaid and Graphviz DOT, and writes SVG or PNG.",
      logo: { src: "./src/assets/logo.svg", replacesTitle: true, alt: "zuzu" },
      favicon: "/favicon.svg",
      social: [{ icon: "github", label: "GitHub", href: "https://github.com/xo/zuzu" }],
      editLink: { baseUrl: "https://github.com/xo/zuzu-site/edit/main/" },
      customCss: ["./src/styles/site.css"],
      expressiveCode: { themes: ["one-dark-pro", "one-light"] },
      components: { Head: "./src/components/Head.astro" },
      // A link to a page that does not exist stops the build. The twins,
      // llms.txt and the files of public/ are not pages, so they are named
      // here.
      plugins: [
        starlightLinksValidator({
          exclude: ({ link }) =>
            link === "/llms.txt" ||
            link === "/llms-full.txt" ||
            link.endsWith(".md") ||
            link.startsWith("/examples/"),
        }),
      ],
      sidebar: [
        { label: "Get started", items: [{ autogenerate: { directory: "start" } }] },
        { label: "Guides", items: [{ autogenerate: { directory: "guides" } }] },
        { label: "Gallery", items: [{ autogenerate: { directory: "gallery" } }] },
        { label: "Compare", items: [{ autogenerate: { directory: "compare" } }] },
        { label: "Project", items: [{ autogenerate: { directory: "project" } }] },
      ],
    }),
  ],
});
