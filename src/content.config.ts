// The pages of the site are the Markdown files of src/content/docs. Their
// frontmatter is Starlight's. See docs/CONTENT.md.
import { defineCollection } from "astro:content";
import { docsLoader } from "@astrojs/starlight/loaders";
import { docsSchema } from "@astrojs/starlight/schema";

export const collections = {
  docs: defineCollection({ loader: docsLoader(), schema: docsSchema() }),
};
