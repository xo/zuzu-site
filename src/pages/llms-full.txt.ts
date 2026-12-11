// llms-full.txt: every page of the site as Markdown, in the order of the
// sidebar, in one file. The pages of the gallery list hundreds of examples,
// so this file names them and links their twins instead of holding them.
// See src/lib/twins.ts.
import type { APIRoute } from "astro";
import { isGallery, pages, twin, twinPath } from "../lib/twins";

export const GET: APIRoute = async ({ site }) => {
  const base = site ?? new URL("https://zuzu.xoxo.sh");
  const all = await pages();
  const text = all
    .map((p) =>
      isGallery(p)
        ? `# ${p.data.title}\n\n${p.data.description ?? ""}\n\nThe examples: ${new URL(twinPath(p), base)}\n`
        : twin(p, base)
    )
    .join("\n---\n\n");
  return new Response(text, { headers: { "Content-Type": "text/plain; charset=utf-8" } });
};
