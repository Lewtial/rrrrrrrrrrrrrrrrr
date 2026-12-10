import argparse
import math

import matplotlib.pyplot as plt
import numpy as np
from matplotlib.patches import Circle, FancyArrowPatch, Rectangle


parser = argparse.ArgumentParser()
parser.add_argument("output")
parser.add_argument("--radio", type=int, default=14)
parser.add_argument("--radio-anterior", type=int)
args = parser.parse_args()
radius = args.radio
previous_radius = args.radio_anterior
speed = 12
background = "#0d1729"
ink = "#ebf4ff"
muted = "#a9bbd2"
cyan = "#59e0f2"
orange = "#ffbd76"

fig = plt.figure(figsize=(9.2, 8), facecolor=background, dpi=160)
fig.text(0.10, 0.925, "Recorrido del cursor", color=ink, fontsize=28, weight="bold")
fig.text(0.10, 0.875, "Una cuadrícula ampliada · Cada cuadro representa 1 píxel", color=muted, fontsize=11.5)

ax = fig.add_axes([0.09, 0.17, 0.82, 0.67], facecolor=background)
border = radius + 2.5
diameter_y = -radius - 4.25
ax.set(xlim=(-radius - 7, radius + 7), ylim=(diameter_y - 2.75, border + 0.5), aspect="equal")
ax.axis("off")
for coordinate in np.arange(-border, border + 1):
    ax.plot([coordinate, coordinate], [-border, border], color="#20344e", lw=0.55, zorder=0)
    ax.plot([-border, border], [coordinate, coordinate], color="#20344e", lw=0.55, zorder=0)

angle = np.linspace(0, 2 * math.pi, 1080)
distance = radius + 0.7 * np.sin(3 * angle + 0.4) + 0.3 * np.cos(5 * angle - 0.7)
x = distance * np.cos(angle)
y = -distance * np.sin(angle)
ax.add_patch(Circle((0, 0), previous_radius or radius, fill=False, ls="--", lw=1.15, edgecolor="#899bb1"))
ax.plot(x, y, color=cyan, lw=2.5)
if previous_radius:
    ax.text(0, -0.62 * previous_radius, f"Radio anterior · {previous_radius} px",
            color=muted, ha="center", fontsize=10.5)

for start in (0.55, 2.65, 4.70):
    first = int(start / (2 * math.pi) * (len(angle) - 1))
    last = first + 28
    ax.add_patch(FancyArrowPatch(
        (x[first], y[first]), (x[last], y[last]), arrowstyle="-|>",
        color=cyan, lw=1.6, mutation_scale=14, zorder=4,
    ))

ax.add_patch(Rectangle((-0.5, -0.5), 1, 1, facecolor=orange, edgecolor=orange, zorder=5))
ax.annotate("Centro · 1 × 1 px", xy=(-0.45, 0.45), xytext=(-0.75 * radius, 0.36 * radius),
            arrowprops={"arrowstyle": "-", "color": orange, "lw": 1.2},
            color=orange, fontsize=11.5, weight="bold")
ax.annotate("", xy=(radius, 0), xytext=(0.6, 0),
            arrowprops={"arrowstyle": "->", "color": ink, "lw": 1.35})
ax.text(0.54 * radius, 0.85, f"Radio · {radius} px", color=ink, ha="center", fontsize=11.5)

ax.plot([-radius, -radius], [-radius, diameter_y], ls=":", color=muted, lw=1)
ax.plot([radius, radius], [-radius, diameter_y], ls=":", color=muted, lw=1)
ax.annotate("", xy=(radius, diameter_y), xytext=(-radius, diameter_y),
            arrowprops={"arrowstyle": "<->", "color": ink, "lw": 1.35})
ax.text(0, diameter_y - 1.2, f"Diámetro nominal · {2 * radius} px",
        color=ink, ha="center", va="top", fontsize=12)

fig.text(0.10, 0.103, f"{speed} vueltas por segundo", color=cyan, fontsize=14, weight="bold")
fig.text(0.10, 0.063, f"≈ {1000 / speed:.0f} ms por vuelta · El radio fluctúa alrededor de 1 px",
         color=muted, fontsize=10.5)

fig.savefig(args.output, facecolor=background)
