"""Draws the horsepower and the miles per gallon of 406 cars with
Matplotlib, with a color for each origin."""

import json

import matplotlib

matplotlib.use("svg")
import matplotlib.pyplot as plt  # noqa: E402

with open("data/cars.json") as f:
    cars = json.load(f)

fig, ax = plt.subplots(figsize=(4.6, 3.0), dpi=100)
for origin in ["Europe", "Japan", "USA"]:
    pts = [
        (c["Horsepower"], c["Miles_per_Gallon"])
        for c in cars
        if c["Origin"] == origin and c["Horsepower"] is not None and c["Miles_per_Gallon"] is not None
    ]
    ax.scatter([p[0] for p in pts], [p[1] for p in pts], s=8, label=origin)
ax.legend(fontsize=7)
fig.tight_layout()
fig.savefig("original.svg")
