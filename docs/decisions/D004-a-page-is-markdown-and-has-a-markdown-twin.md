# D4. A page is Markdown, and has a Markdown twin

Status: Proposed.

A page is a `.md` file. Anything that is more than Markdown is a directive of
`src/lib/directives.mjs`, such as `::program` and `::gallery`, which writes
both the HTML of the page and the Markdown of its twin. Coding agents read
the site as well as people. For each page, `src/pages/[...slug].md.ts` serves
the twin at the address of the page with `.md`. `/llms.txt` lists the twins,
in the form of https://llmstxt.org, and `/llms-full.txt` holds the guides and
the project pages in one file. A page of the gallery is too large for
`/llms-full.txt`, so it gets a pointer to its twin there.
