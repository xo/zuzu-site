// The Markdown twin of each page, at the address of the page with .md, such
// as /start/install.md. See src/lib/twins.ts.
import type { APIRoute, GetStaticPaths } from "astro";
import { pages, pagePath, twin } from "../lib/twins";

export const getStaticPaths: GetStaticPaths = async () =>
  (await pages()).map((page) => ({ params: { slug: page.id }, props: { page } }));

export const GET: APIRoute = ({ props, site }) => {
  const base = site ?? new URL("https://zuzu.xoxo.sh");
  return new Response(twin(props.page, base), {
    headers: {
      "Content-Type": "text/markdown; charset=utf-8",
      // The page of the twin is the canonical address (D4, D7). A static
      // host drops this header, so the twin also names its page.
      Link: `<${new URL(pagePath(props.page), base)}>; rel="canonical"`,
    },
  });
};
