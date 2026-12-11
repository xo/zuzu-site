# D3. The pages load nothing from another host

Status: Proposed.

The pages load no font, script, style, image or analytics from another host,
as in chromedp-site. A reader is not tracked, and the site works when another
host is down. The fonts, IBM Plex Sans and Excalifont, are served from
`public/fonts/`, made by `scripts/fonts.py` from the fonts that zuzu bundles.
`scripts/check-dist.mjs` checks the built pages and every SVG.
