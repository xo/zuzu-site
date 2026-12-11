// The text of the Markdown twins of the pages, of llms.txt and of
// llms-full.txt, for agents. A twin is the Markdown file of a page, with each
// directive replaced by Markdown (src/lib/directives.mjs). The pages and the
// twins come from the same files, so they hold the same facts. See D4.
import { getCollection, type CollectionEntry } from "astro:content";
import { expand } from "./directives.mjs";

type Page = CollectionEntry<"docs">;

/** The groups of the sidebar, in its order, with their folders. */
export const groups: [string, string][] = [
  ["Get started", "start"],
  ["Guides", "guides"],
  ["Gallery", "gallery"],
  ["Compare", "compare"],
  ["Project", "project"],
];

/** pages returns the pages of the site, in the order of the sidebar. */
export async function pages(): Promise<Page[]> {
  const all = await getCollection("docs");
  const order = (p: Page) => p.data.sidebar?.order ?? 1000;
  const out: Page[] = all.filter((p) => p.id === "index");
  for (const [, dir] of groups) {
    out.push(
      ...all
        // The id of the index page of a folder is the name of the folder.
        .filter((p) => p.id === dir || p.id.startsWith(dir + "/"))
        .sort((a, b) => order(a) - order(b) || a.data.title.localeCompare(b.data.title))
    );
  }
  return out;
}

/** twinPath returns the address of the twin of a page, such as /start/install.md. */
export function twinPath(p: Page): string {
  return `/${p.id}.md`;
}

/** pagePath returns the address of a page, such as /start/install/. */
export function pagePath(p: Page): string {
  return p.id === "index" ? "/" : `/${p.id}/`;
}

/** isGallery reports whether a page lists the examples of a front end. */
export function isGallery(p: Page): boolean {
  return /^::gallery\{/m.test(p.body ?? "");
}

/** twin returns the Markdown twin of a page. */
export function twin(p: Page, site: URL): string {
  const head = [`# ${p.data.title}`, ""];
  if (p.data.description) head.push(`> ${p.data.description}`, "");
  head.push(`The page: ${new URL(pagePath(p), site)}`, "", "");
  return (
    head.join("\n") +
    expand(p.body ?? "", p.filePath ?? `src/content/docs/${p.id}.md`).trim() +
    "\n"
  );
}
