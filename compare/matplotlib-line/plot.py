"""Draws the price of five stocks from 2000 to 2010 with Matplotlib."""

import csv
from collections import defaultdict
from datetime import datetime

import matplotlib

matplotlib.use("svg")
import matplotlib.pyplot as plt  # noqa: E402

by = defaultdict(list)
with open("data/stocks.csv", newline="") as f:
    for r in csv.DictReader(f):
        by[r["symbol"]].append((datetime.strptime(r["date"], "%b %d %Y"), float(r["price"])))

fig, ax = plt.subplots(figsize=(4.6, 3.0), dpi=100)
for sym, pts in sorted(by.items()):
    ax.plot([p[0] for p in pts], [p[1] for p in pts], label=sym, linewidth=1.2)
ax.legend(fontsize=7)
fig.tight_layout()
fig.savefig("original.svg")
