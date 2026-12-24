// The directives of the pages, and their text for the Markdown twins of the
// pages. A page is Markdown with these leaf directives, each on a line of its
// own (D4):
//
//   ::program{name="first-chart"}
//   ::gallery{front="vega-lite"}
//   ::fronts
//   ::showcase{items="vega-lite/bar_grouped mermaid/sequence-01-basic"}
//   ::compare
//   ::schemes
//
// ::program shows the Go program programs/<name>/main.go and the images that
// it writes. ::gallery shows every example of a front end, with the menus of
// the mode, the scheme and the look. ::fronts shows the front ends and the
// number of their examples. ::showcase shows some examples of the gallery,
// by front end and slug. ::compare shows the comparisons of the folder
// compare. ::schemes lists the color schemes of zuzu. cmd/gen writes the data
// that they read, in src/data/generated/. A wrong directive stops the build.
// The functions of this file give the HTML of the site and the Markdown of
// the twins (src/pages/[...slug].md.ts), so both show the same facts. See
// docs/CONTENT.md.

import { existsSync, readdirSync, readFileSync } from "node:fs";
import { pathToFileURL } from "node:url";

// The root of the repository. The build and the tests run there.
const root = pathToFileURL(process.cwd() + "/");
const nameRE = /^[a-z0-9][a-z0-9-]*$/;

/** The address of the repository of the site on GitHub. */
export const repoURL = "https://github.com/xo/zuzu-site";

/** The address of the site, for the absolute links of the twins. */
export const siteURL = process.env.SITE_URL ?? "https://zuzu.xoxo.sh";

/** escape returns s with the characters that HTML reads replaced. */
export function escape(s) {
  return String(s)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

/** generated reads a file of src/data/generated/, which cmd/gen writes. */
function generated(name, where) {
  const file = new URL(`src/data/generated/${name}`, root);
  if (!existsSync(file)) {
    throw new Error(`${where}: src/data/generated/${name} does not exist. Run go run ./cmd/gen`);
  }
  return JSON.parse(readFileSync(file, "utf8"));
}

/**
 * oneLine returns s escaped for HTML, with each line break as a character
 * reference. Markdown ends a block of HTML at a blank line, so the HTML of
 * a directive must not hold one.
 */
function oneLine(s) {
  return escape(s).replaceAll("\r", "").replaceAll("\n", "&#10;");
}

/** fence returns a Markdown code block. */
function fence(lang, text, title = "") {
  const t = title ? ` title="${title}"` : "";
  return "````" + lang + t + "\n" + text.replace(/\n+$/, "") + "\n````";
}

// ---------------------------------------------------------------- programs

/**
 * programFiles returns the files of programs/<name>/: main.go and the images
 * that it writes, which its test checks.
 */
function programFiles(name, where) {
  if (!nameRE.test(name ?? "")) {
    throw new Error(`${where}: ::program needs name="<name>", with a-z, 0-9 and -`);
  }
  const dir = new URL(`programs/${name}/`, root);
  if (!existsSync(new URL("main.go", dir))) {
    throw new Error(`${where}: programs/${name}/main.go does not exist`);
  }
  const code = readFileSync(new URL("main.go", dir), "utf8");
  const images = readdirSync(dir)
    .filter((f) => /\.(png|svg)$/.test(f))
    .sort();
  if (images.length === 0) {
    throw new Error(`${where}: programs/${name}/ holds no image. Run go test ./programs/ -update`);
  }
  return { code, images };
}

/** programMarkdown returns a program and its images as Markdown, for a twin. */
export function programMarkdown(name, where = "a page") {
  const { code, images } = programFiles(name, where);
  const out = [fence("go", code, "main.go")];
  out.push(
    `In a module that requires \`github.com/xo/zuzu\`, \`go run .\` writes ${images.map((f) => `\`${f}\``).join(" and ")}:`
  );
  for (const f of images)
    out.push(`![${f}, as the program writes it](${siteURL}/programs/${name}/${f})`);
  return out.join("\n\n");
}

/** programSite returns a program and its images, for a page of the site. */
export function programSite(name, where = "a page") {
  const { code, images } = programFiles(name, where);
  const figs = images
    .map(
      (f) =>
        `<figure class="zz-output"><img src="/programs/${name}/${f}" alt="${escape(f)}, as the program writes it" loading="lazy" decoding="async" />` +
        `<figcaption><code>${escape(f)}</code></figcaption></figure>`
    )
    .join("");
  return [
    fence("go", code, "main.go"),
    `<p>In a module that requires <code>github.com/xo/zuzu</code>, <code>go run .</code> writes ${images.map((f) => `<code>${escape(f)}</code>`).join(" and ")}:</p>`,
    `<div class="zz-outputs not-content">${figs}</div>`,
  ].join("\n\n");
}

// ----------------------------------------------------------------- gallery

/** frontOf returns the front end with the id, or throws. */
function frontOf(site, id, where) {
  const f = site.fronts.find((f) => f.id === id);
  if (!f) {
    const ids = site.fronts.map((f) => f.id).join(", ");
    throw new Error(`${where}: ::gallery needs front="<id>", one of ${ids}`);
  }
  return f;
}

/** altOf returns the text that describes the image of an example. */
function altOf(ex, front) {
  const what = ex.description ? `: ${ex.description}` : "";
  return `${ex.title}, a ${front.title} example that zuzu drew${what}`;
}

/**
 * sourcePath returns the path of the source of an example from the root of
 * the repository, as SourcePath of internal/gallery does.
 */
function sourcePath(ex) {
  return ex.file.startsWith("showcase/") ? ex.file : `examples/${ex.file}`;
}

/** sourceLang returns the language of the code block of a source. */
function sourceLang(ex) {
  return ex.dialect === "vega" || ex.dialect === "vegalite"
    ? "json"
    : ex.dialect === "dot"
      ? "dot"
      : "mermaid";
}

/**
 * card returns the figure of an example. The image is the file of the light
 * mode, so that a reader with no script and a crawler see it. The script of
 * the gallery, src/scripts/gallery.ts, puts the SVG of the variant that the
 * menus select inline, so that it draws in the fonts of the site.
 */
function card(ex, front, { source = true } = {}) {
  const [w, h] = ex.sizes["light-standard"] ?? [0, 0];
  const base = `/gallery/${ex.front}/${ex.slug}/`;
  const sizes = escape(JSON.stringify(ex.sizes));
  const img = w
    ? `<img src="${base}light-standard.svg" width="${w}" height="${h}" alt="${oneLine(altOf(ex, front))}" loading="lazy" decoding="async" />`
    : `<p class="zz-error">zuzu could not draw this example.</p>`;
  let caption = `<a class="zz-card__title" href="#${escape(ex.slug)}">${escape(ex.title)}</a>`;
  if (ex.description) caption += `<span class="zz-card__desc">${oneLine(ex.description)}</span>`;
  const notes = [...(ex.errors ?? []), ...(ex.issues ?? [])];
  if (notes.length > 0) {
    caption +=
      `<details class="zz-card__notes"><summary>zuzu reports ${notes.length === 1 ? "1 note" : notes.length + " notes"}</summary><ul>` +
      notes.map((n) => `<li>${oneLine(n)}</li>`).join("") +
      `</ul></details>`;
  }
  if (source) {
    const text = readFileSync(new URL(sourcePath(ex), root), "utf8");
    caption +=
      `<details class="zz-card__source"><summary>Source</summary>` +
      `<pre><code class="language-${sourceLang(ex)}">${oneLine(text)}</code></pre>` +
      `<a href="/examples/${escape(ex.file)}">${escape(ex.file.split("/").pop())}</a></details>`;
  }
  return (
    `<figure class="zz-card" id="${escape(ex.slug)}" data-base="${base}" data-file="/examples/${escape(ex.file)}" ` +
    `data-dialect="${ex.dialect}" data-live="${ex.live}" data-sizes="${sizes}">` +
    `<div class="zz-card__views"><div class="zz-view" data-pane="a">${img}</div><div class="zz-view" data-pane="b" hidden></div></div>` +
    `<figcaption>${caption}</figcaption></figure>`
  );
}

/** selectHTML returns a menu of the toolbar. */
function selectHTML(pane, name, label, options, value) {
  const opts = options
    .map(
      ([v, text]) =>
        `<option value="${escape(v)}"${v === value ? " selected" : ""}>${escape(text)}</option>`
    )
    .join("");
  return `<label><span>${label}</span><select data-pane="${pane}" data-name="${name}">${opts}</select></label>`;
}

/**
 * toolbarHTML returns the menus of the gallery: the mode, the scheme and the
 * look of the left side, and the same three for the right side, which the
 * box "Side by side" shows.
 */
export function toolbarHTML(site) {
  const modes = [
    ["site", "Follow the site"],
    ["light", "Light"],
    ["dark", "Dark"],
  ];
  const schemes = site.schemes.map((s) => [s.name, s.name]);
  const looks = [
    ["standard", "Standard"],
    ["excalidraw", "Hand-drawn (Excalidraw)"],
  ];
  const pane = (p, title) =>
    `<fieldset class="zz-pane" data-pane="${p}"${p === "b" ? " hidden" : ""}><legend>${title}</legend>` +
    selectHTML(p, "mode", "Mode", modes, "site") +
    selectHTML(p, "scheme", "Scheme", schemes, p === "b" ? "catppuccin" : "zuzu") +
    selectHTML(p, "look", "Look", looks, p === "b" ? "excalidraw" : "standard") +
    `</fieldset>`;
  return (
    `<div class="zz-toolbar not-content" data-toolbar>` +
    pane("a", "Left") +
    `<label class="zz-compare"><input type="checkbox" data-name="compare" /> <span>Side by side</span></label>` +
    pane("b", "Right") +
    `<p class="zz-status" data-status aria-live="polite"></p>` +
    `</div>`
  );
}

/** groupsOf returns the examples of a front end by group, in order. */
function groupsOf(gallery, front) {
  const groups = new Map();
  for (const ex of gallery.examples.filter((e) => e.front === front)) {
    if (!groups.has(ex.group)) groups.set(ex.group, []);
    groups.get(ex.group).push(ex);
  }
  return groups;
}

/** slugOf returns an id for the heading of a group. */
function slugOf(s) {
  return s
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");
}

/** galleryHTML returns every example of a front end, by group. */
export function galleryHTML(id, where = "a page") {
  const site = generated("site.json", where);
  const gallery = generated("gallery.json", where);
  const front = frontOf(site, id, where);
  const groups = groupsOf(gallery, id);
  const nav =
    groups.size > 1
      ? `<nav class="zz-groups not-content" aria-label="Groups"><ul>` +
        [...groups]
          .map(
            ([g, list]) =>
              `<li><a href="#${slugOf(g)}">${escape(g)}</a> <span>${list.length}</span></li>`
          )
          .join("") +
        `</ul></nav>`
      : "";
  const body = [...groups]
    .map(
      ([g, list]) =>
        (groups.size > 1 ? `<h2 id="${slugOf(g)}">${escape(g)}</h2>` : "") +
        `<div class="zz-grid${g === "Highlights" ? " zz-grid--highlights" : ""} not-content">${list.map((ex) => card(ex, front)).join("")}</div>`
    )
    .join("");
  return toolbarHTML(site) + nav + body;
}

/** galleryMarkdown returns the examples of a front end as Markdown lists. */
export function galleryMarkdown(id, where = "a page") {
  const site = generated("site.json", where);
  const gallery = generated("gallery.json", where);
  const front = frontOf(site, id, where);
  const out = [
    `The ${front.count} ${front.title} examples of the gallery, drawn by zuzu ${site.version}. ` +
      `Each item links the source, which \`zuzu.Parse\` reads as it is, and the SVG of the light and the dark mode. ` +
      `A spec reads its data from ${siteURL}/examples/data/.`,
  ];
  for (const [g, list] of groupsOf(gallery, id)) {
    out.push("", `### ${g}`, "");
    for (const ex of list) {
      const desc = ex.description ? `: ${ex.description}` : "";
      const base = `${siteURL}/gallery/${ex.front}/${ex.slug}/`;
      const notes = (ex.issues ?? []).length ? ` zuzu reports: ${ex.issues.join(" ")}` : "";
      out.push(
        `- ${ex.title}${desc} Source: ${siteURL}/examples/${ex.file}. Images: ${base}light-standard.svg, ${base}dark-standard.svg.${notes}`
      );
    }
  }
  return out.join("\n");
}

/** frontsMarkdown returns the front ends and their counts, as a table. */
export function frontsMarkdown(where = "a page") {
  const site = generated("site.json", where);
  const rows = site.fronts.map(
    (f) => `| [${f.title}](/gallery/${f.id}/) | ${f.count} | ${f.original} |`
  );
  return [
    `zuzu ${site.version} draws ${site.examples} examples, in the light and the dark mode and in ${site.schemes.length} color schemes.`,
    "",
    "| Language | Examples | Drawn upstream by |",
    "| --- | --- | --- |",
    ...rows,
  ].join("\n");
}

/** findExamples returns the examples that items names, as front/slug. */
function findExamples(gallery, items, where) {
  return items.map((key) => {
    const [front, slug] = key.split("/");
    const ex = gallery.examples.find((e) => e.front === front && e.slug === slug);
    if (!ex) throw new Error(`${where}: ::showcase names ${key}, which the gallery does not hold`);
    return ex;
  });
}

/** showcaseHTML returns some examples of the gallery, with no source. */
export function showcaseHTML(items, where = "a page") {
  const site = generated("site.json", where);
  const gallery = generated("gallery.json", where);
  const list = findExamples(gallery, items, where);
  const cards = list
    .map((ex) => card(ex, frontOf(site, ex.front, where), { source: false }))
    .join("");
  return `<div class="zz-grid zz-grid--showcase not-content" data-showcase>${cards}</div>`;
}

/** showcaseMarkdown returns the examples of a showcase as a Markdown list. */
export function showcaseMarkdown(items, where = "a page") {
  const gallery = generated("gallery.json", where);
  return findExamples(gallery, items, where)
    .map(
      (ex) =>
        `- ${ex.title} (${ex.front}): source ${siteURL}/examples/${ex.file}, image ${siteURL}/gallery/${ex.front}/${ex.slug}/light-standard.svg`
    )
    .join("\n");
}

/** schemesMarkdown returns the names of the color schemes. */
export function schemesMarkdown(where = "a page") {
  const site = generated("site.json", where);
  return (
    `zuzu ${site.version} has ${site.schemes.length} color schemes. Give one to a render with ` +
    "`zuzu.WithScheme`, after `theme.Lookup` finds it by its name:\n\n" +
    site.schemes.map((s) => `\`${s.name}\``).join(", ") +
    "."
  );
}

/** schemesHTML returns the color schemes with a swatch of each. */
export function schemesHTML(where = "a page") {
  const site = generated("site.json", where);
  const items = site.schemes
    .map(
      (s) =>
        `<li><span class="zz-swatch" aria-hidden="true">${s.colors.map((c) => `<i style="background:${escape(c)}"></i>`).join("")}</span><code>${escape(s.name)}</code></li>`
    )
    .join("");
  return (
    `<p>zuzu ${escape(site.version)} has ${site.schemes.length} color schemes. Each swatch shows the first five colors of the scheme in the light mode.</p>` +
    `<ul class="zz-schemes not-content">${items}</ul>`
  );
}

// ----------------------------------------------------------------- compare

/** goSnippet returns the Go code that draws a source of a comparison. */
function goSnippet(it) {
  return [
    `src, err := os.ReadFile(${JSON.stringify(it.source)})`,
    "if err != nil {",
    "\tlog.Fatal(err)",
    "}",
    "chart, _, err := zuzu.Parse(src)",
    "if err != nil {",
    "\tlog.Fatal(err)",
    "}",
    `// zuzu reads data by url only through a loader that you give.`,
    `report, err := chart.SVG(ctx, w, zuzu.WithLoader(zuzu.FSLoader(os.DirFS("."))))`,
  ].join("\n");
}

/** compareItems returns the comparisons that cmd/gen wrote. */
function compareItems(where) {
  const data = generated("compare.json", where);
  if (data.items.length === 0) throw new Error(`${where}: compare/ holds no comparison`);
  return data.items;
}

/** compareHTML returns every comparison, for the page of the site. */
export function compareHTML(where = "a page") {
  return compareItems(where)
    .map((it) => {
      const [ow, oh] = it.sizes.original;
      const [zw, zh] = it.sizes["zuzu-light"];
      const base = `/compare/${it.id}/`;
      const sizes = escape(
        JSON.stringify({
          "light-standard": it.sizes["zuzu-light"],
          "dark-standard": it.sizes["zuzu-dark"],
        })
      );
      const tool = it.toolSource
        ? fence(it.toolLang, it.toolSourceText, `${it.tool}: ${it.toolSource}`) +
          "\n\n" +
          fence(it.lang, it.sourceText, `zuzu: ${it.source}`)
        : fence(it.lang, it.sourceText, `${it.source}, which both read`);
      const notes = (it.issues ?? []).length
        ? `<p class="zz-note">zuzu reports: ${it.issues.map(escape).join(" ")}</p>`
        : "";
      return [
        `<h2 id="${it.id}">${escape(it.title)}</h2>`,
        `<p>${escape(it.summary)}</p>`,
        `<div class="zz-vs not-content">` +
          `<figure><img src="${base}original.svg" width="${ow}" height="${oh}" alt="${escape(it.title)}, drawn by ${escape(it.tool)}" loading="lazy" decoding="async" />` +
          `<figcaption>${escape(it.tool)} ${escape(it.version)}</figcaption></figure>` +
          `<figure class="zz-card zz-card--bare" data-base="${base}" data-static-names="zuzu" data-sizes="${sizes}">` +
          `<div class="zz-card__views"><div class="zz-view" data-pane="a"><img src="${base}zuzu-light.svg" width="${zw}" height="${zh}" alt="${escape(it.title)}, drawn by zuzu" loading="lazy" decoding="async" /></div></div>` +
          `<figcaption>zuzu</figcaption></figure>` +
          `</div>`,
        notes,
        `<details class="zz-code"><summary>The sources and the commands</summary>\n\n${tool}\n\n` +
          fence("sh", it.command, `${it.tool}`) +
          "\n\n" +
          fence("go", goSnippet(it), "zuzu") +
          "\n\n</details>",
        `<p>${escape(it.note)}</p>`,
      ].join("\n\n");
    })
    .join("\n\n");
}

/** compareMarkdown returns every comparison, for the twin of the page. */
export function compareMarkdown(where = "a page") {
  return compareItems(where)
    .map((it) => {
      const out = [`## ${it.title}`, "", it.summary, ""];
      if (it.toolSource) {
        out.push(fence(it.toolLang, it.toolSourceText, `${it.tool}: ${it.toolSource}`), "");
        out.push(fence(it.lang, it.sourceText, `zuzu: ${it.source}`), "");
      } else {
        out.push(fence(it.lang, it.sourceText, `${it.source}, which both read`), "");
      }
      out.push(
        `${it.tool} ${it.version} drew ${siteURL}/compare/${it.id}/original.svg with:`,
        "",
        fence("sh", it.command),
        ""
      );
      out.push(
        `zuzu drew ${siteURL}/compare/${it.id}/zuzu-light.svg and ${siteURL}/compare/${it.id}/zuzu-dark.svg with:`,
        "",
        fence("go", goSnippet(it)),
        ""
      );
      if ((it.issues ?? []).length) out.push(`zuzu reports: ${it.issues.join(" ")}`, "");
      out.push(it.note);
      return out.join("\n");
    })
    .join("\n\n");
}

// -------------------------------------------------------------- the twins

/** attrOf returns an attribute of a directive, as text. */
function attrOf(attrs, name) {
  return new RegExp(`${name}="([^"]*)"`).exec(attrs)?.[1] ?? "";
}

/** words returns the words of an attribute that lists names. */
function words(s) {
  return s.split(/\s+/).filter(Boolean);
}

/**
 * expand returns the Markdown of a page with each directive replaced by its
 * Markdown, for the twins of the pages and for llms-full.txt.
 */
export function expand(markdown, where) {
  return markdown.replace(
    /^::(program|gallery|fronts|showcase|compare|schemes)(?:\[([^\]]*)\])?(?:\{([^}]*)\})?[ \t]*$/gm,
    (_, directive, _caption = "", attrs = "") => {
      switch (directive) {
        case "program":
          return programMarkdown(attrOf(attrs, "name"), where);
        case "gallery":
          return galleryMarkdown(attrOf(attrs, "front"), where);
        case "fronts":
          return frontsMarkdown(where);
        case "showcase":
          return showcaseMarkdown(words(attrOf(attrs, "items")), where);
        case "compare":
          return compareMarkdown(where);
        default:
          return schemesMarkdown(where);
      }
    }
  );
}

/**
 * The Satteri plugin of the directives.
 *
 * @returns {NonNullable<import("@astrojs/markdown-satteri").SatteriProcessorOptions["mdastPlugins"]>[number]}
 */
export function directives() {
  return {
    name: "zuzu-directives",
    leafDirective(node, ctx) {
      const where = ctx.fileURL ? decodeURIComponent(new URL(ctx.fileURL).pathname) : "a page";
      const a = node.attributes ?? {};
      switch (node.name) {
        case "program":
          return { raw: programSite(a.name ?? "", where), mdxExpressions: false };
        case "gallery":
          return { raw: galleryHTML(a.front ?? "", where), mdxExpressions: false };
        case "fronts":
          return { raw: frontsMarkdown(where), mdxExpressions: false };
        case "showcase":
          return { raw: showcaseHTML(words(a.items ?? ""), where), mdxExpressions: false };
        case "compare":
          return { raw: compareHTML(where), mdxExpressions: false };
        case "schemes":
          return { raw: schemesHTML(where), mdxExpressions: false };
      }
    },
  };
}
