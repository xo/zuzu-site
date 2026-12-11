# Building and publishing the site

## The build

```bash
pnpm install --frozen-lockfile
pnpm run build
```

The build writes the site to `dist/`. It needs Go and Node.js, and no
network. `SITE_URL` sets the address of the site in the canonical links, the
sitemap and the structured data, and is `https://zuzu.xoxo.sh` by default.

The build is about 160 MB. The images of the gallery are 86 MB, and the
WebAssembly renderer is 39 MB. A server that sends SVG, JSON and WebAssembly
with gzip or brotli sends much less: the renderer is about 7.5 MB with
brotli.

## The host

The site is at `https://zuzu.xoxo.sh`. A separate piece of work sets up the
host, so this repository holds no workflow that publishes it. The host must:

1. Serve `dist/` as static files, with `index.html` for a folder.
2. Send `application/wasm` for `.wasm`, so that the browser compiles the
   renderer as it downloads.
3. Send `text/markdown; charset=utf-8` for `.md`, and `text/plain` for
   `/llms.txt` and `/llms-full.txt`.
4. Compress SVG, JSON, JavaScript, CSS, Markdown and WebAssembly.
5. Send `404.html` for a missing page.

After the site is up, submit `https://zuzu.xoxo.sh/sitemap-index.xml` to
Google Search Console and Bing Webmaster Tools. `docs/BACKLOG.md` lists the
rest of the work to make the site found.
