"""Writes the fonts of the site to public/fonts from the module of zuzu.

zuzu measures its text in IBM Plex Sans and, for the look drawn by hand, in
Excalifont. An SVG that the page shows inline draws its text in the fonts of
the page, so the page serves the same fonts. zuzu holds IBM Plex Sans as one
collection in WOFF2, and a browser reads one face to a file, so this script
writes each face to a file of its own. Run it in the root of the repository
when go.mod requires a new version of zuzu. It needs fontTools, brotli and
the command woff2_decompress:

    python3 -I scripts/fonts.py "$(go list -m -f '{{.Dir}}' github.com/xo/zuzu)"
"""

import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from fontTools.ttLib import TTCollection

NAMES = {
    ("Regular", 400): "IBMPlexSans-Regular",
    ("Italic", 400): "IBMPlexSans-Italic",
    ("Medium", 500): "IBMPlexSans-Medium",
    ("Medium Italic", 500): "IBMPlexSans-MediumItalic",
    ("SemiBold", 600): "IBMPlexSans-SemiBold",
    ("SemiBold Italic", 600): "IBMPlexSans-SemiBoldItalic",
}


def main(zuzu):
    out = Path("public/fonts")
    out.mkdir(parents=True, exist_ok=True)
    src = Path(zuzu) / "text/fonts/IBMPlexSans.woff2"
    # woff2_decompress of Google reads a collection, which fontTools does
    # not. It writes the file next to its input, with the suffix .ttf.
    tmp = Path(tempfile.mkdtemp())
    shutil.copy(src, tmp / "plex.woff2")
    subprocess.run(["woff2_decompress", str(tmp / "plex.woff2")], check=True)
    coll = TTCollection(str(tmp / "plex.ttf"))
    for font in coll.fonts:
        sub = font["name"].getDebugName(17) or font["name"].getDebugName(2)
        weight = font["OS/2"].usWeightClass
        name = NAMES[(sub, weight)]
        font.flavor = "woff2"
        font.save(str(out / f"{name}.woff2"))
        print(out / f"{name}.woff2")
    shutil.rmtree(tmp)
    shutil.copy(Path(zuzu) / "text/fonts/LICENSE.txt", out / "LICENSE-IBMPlexSans.txt")
    shutil.copy(Path(zuzu) / "text/excalifont/Excalifont-Regular.woff2", out / "Excalifont-Regular.woff2")
    shutil.copy(Path(zuzu) / "text/excalifont/LICENSE.txt", out / "LICENSE-Excalifont.txt")


if __name__ == "__main__":
    main(sys.argv[1])
