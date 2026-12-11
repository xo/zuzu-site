// Writes public/favicon.svg from the logo, src/assets/logo.svg. The favicon
// is the first "u" of the logo, with its bars: the paths of the letters
// whose first point is between x 560 and x 800, with the glow of the logo.
// Run it in the root of the repository when the logo changes:
//
//   node scripts/favicon.mjs

import { readFileSync, writeFileSync } from "node:fs";

const logo = readFileSync("src/assets/logo.svg", "utf8");
let removed = 0;
const svg = logo
  .replace(/<path d="m([0-9.]+)[^"]*"[^>]*\/>/g, (path, x) => {
    if (Number(x) >= 560 && Number(x) <= 800) return path;
    removed++;
    return "";
  })
  .replace(
    /width="1067" height="350" viewBox="279 284 1067 350"/,
    'width="260" height="260" viewBox="550 330 270 270"'
  );
if (removed === 0 || svg === logo) {
  throw new Error("the logo did not change: check the pattern of scripts/favicon.mjs");
}
writeFileSync("public/favicon.svg", svg);
console.log(`public/favicon.svg: removed ${removed} paths`);
