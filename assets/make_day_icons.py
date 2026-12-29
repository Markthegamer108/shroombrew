"""Makes the tab icons of the special days (shop/fx.js) from logo.svg.

  python make_day_icons.py [OUTPUT_FOLDER]      (needs rsvg-convert)

One picture per day, named after its effect in shop/fx.js. The mushroom is
"mushroom" from Material Design Icons by Austin Andrews (2017), Apache License
2.0; here it is coloured in, turned and dressed up. Everything has to stay
readable at 16 pixels, so each day gets one big idea and no small
details, in flat colours like the normal icon.
"""
import os, re, subprocess, sys

HERE = os.path.dirname(os.path.abspath(__file__))
D = re.search(r'<path id="mushroom" d="([^"]+)"', open(os.path.join(HERE, "logo.svg")).read())[1]
BLUE = "#34beed"


def mush(cap="#fff", stem=None, spots=None, move="", scale=.816, dx=0, dy=0):
    """The mushroom. spots fills the three holes, move turns or leans it."""
    parts = D.split("M15,15")
    at = 12 - 12 * scale
    out = f'<g transform="translate({at + dx} {at + dy}) scale({scale})">'
    if move: out += f'<g transform="{move}">'
    if spots:
        c = spots if isinstance(spots, (list, tuple)) else [spots] * 3
        out += "".join(f'<circle cx="{x}" cy="{y}" r="2.2" fill="{f}"/>' for (x, y), f in zip(((7, 10), (12, 6), (17, 10)), c))
    out += f'<path d="{parts[0]}" fill="{cap}"/><path d="M15,15{parts[1]}" fill="{stem or cap}"/>'
    return out + ("</g>" if move else "") + "</g>"


def dot(x, y, r, c): return f'<circle cx="{x}" cy="{y}" r="{r}" fill="{c}"/>'
def line(d, c, w): return f'<path d="{d}" stroke="{c}" stroke-width="{w}" stroke-linecap="round" stroke-linejoin="round" fill="none"/>'
def petal(x, y, a, c="#f47fb0"): return f'<ellipse cx="{x}" cy="{y}" rx="2.1" ry="1.15" transform="rotate({a} {x} {y})" fill="{c}"/>'
def note(x, y, c, s=1): return f'<g transform="translate({x} {y}) scale({s})"><ellipse cx="0" cy="0" rx="1.7" ry="1.3" fill="{c}"/><path d="M1.5,0V-6.2Q1.9,-4.4 4,-3.6" stroke="{c}" stroke-width="1" fill="none"/></g>'


def pixel_mushroom():
    rows = ["..####..", ".##oo##.", "###oo###", "#o####o#", "#o####o#", "########", "..####..", "..####..", "..####.."]
    s, x0, y0 = 1.875, 4.5, 2.625  # 5 whole pixels at 64
    return '<g shape-rendering="crispEdges">' + "".join(f'<rect x="{x0 + x*s - .02:.2f}" y="{y0 + y*s - .02:.2f}" width="{s + .04}" height="{s + .04}" fill="{"#e2403a" if c == "#" and y < 6 else "#f3e2c0" if c == "#" else "#fff"}"/>'
                   for y, r in enumerate(rows) for x, c in enumerate(r) if c != ".") + "</g>"


# effect name: (background, picture)
DAYS = {
    "snow": (BLUE, mush("#fff", spots=BLUE, dy=-1) + '<path d="M0,20.2Q3.5,17.6 7.5,19.4T15,19T24,19.6V24H0Z" fill="#fff"/>'
             + line("M0,20.2Q3.5,17.6 7.5,19.4T15,19T24,19.6", "#9fdcf5", .7) + dot(3.7, 5, 1.2, "#fff") + dot(20.3, 5, 1.2, "#fff") + dot(4.6, 15.6, 1.2, "#fff") + dot(19.4, 15.6, 1.2, "#fff")),
    "reverse": (BLUE, mush("#fff", spots=BLUE, move="rotate(180 12 12)")),
    "concert": ("#7a1020", '<path d="M0,0H5Q4,12 1.5,24H0ZM24,0H19Q20,12 22.5,24H24Z" fill="#b3182f"/>' + mush("#ffd879", scale=.74)),
    "gloom": ("#7d868c", mush("#e8ecee", spots="#7d868c", dy=1) + line("M4,2L2.8,6M10,.8L9.2,3.2M20.8,2.4L19.6,6.4M2.9,16L1.9,19.2M21.8,16L20.8,19.2", "#3f6f92", 1.5)),
    "lofi": ("#5b7f8c", mush("#fff", spots="#5b7f8c", dy=1.4, scale=.7) + line("M4.6,13V11.5A7.4,7.4 0 0,1 19.4,11.5V13", "#26343a", 1.7)
             + '<rect x="2.6" y="11.5" width="4" height="6" rx="1.7" fill="#26343a"/><rect x="17.4" y="11.5" width="4" height="6" rx="1.7" fill="#26343a"/>'),
    # Never the letters "ss" from the song's name: a sad mushroom.
    "smallcaps": ("#8fa8b4", '<g transform="translate(2.208 2.208) scale(.816)"><path d="M12,2A10,10 0 0,1 22,12A2,2 0 0,1 20,14H4A2,2 0 0,1 2,12A10,10 0 0,1 12,2Z" fill="#e9eff2"/><path d="M15,15L16.27,19.45Q16.6,22 14.35,22H9.65Q7.4,22 7.73,19.45L9,15Z" fill="#e9eff2"/></g>'
                  + dot(8.7, 8.3, 1.25, "#4d6470") + dot(15.3, 8.3, 1.25, "#4d6470") + line("M9.3,12.3Q12,9.7 14.7,12.3", "#4d6470", 1.3) + '<path d="M16.9,10.2Q18.5,12.5 16.9,13.1Q15.3,12.5 16.9,10.2Z" fill="#2f9fd6"/>'),
    "metal": ("#111", mush("#d3202a", stem="#d3202a", spots="#111", dy=1.2, scale=.76) + '<path d="M4.2,9.5Q1.5,6 3.2,1.5Q4.5,5 8,5.7ZM19.8,9.5Q22.5,6 20.8,1.5Q19.5,5 16,5.7Z" fill="#cfd3d6"/>'),
    "coins": ("#2f9e44", mush("#fff", spots="#2f9e44", dx=-2.4, dy=-1.6, scale=.72) + '<ellipse cx="17.6" cy="16.3" rx="4.3" ry="5.5" fill="#a86f00"/><ellipse cx="17.4" cy="16.3" rx="3.5" ry="4.7" fill="#ffd23f"/>' + line("M17.4,13.8V18.8", "#a86f00", 1.5)),
    "stall": ("#8795a1", mush("#fff", dy=-2.6, scale=.68) + dot(6, 20.3, 1.7, "#fff") + dot(12, 20.3, 1.7, "#fff") + dot(18, 20.3, 1.7, "#dfe5ea")),
    "petals": ("#ffc9de", mush("#fff", spots="#ffc9de") + petal(3.7, 4.5, 35) + petal(20.5, 3.6, -30) + petal(3.2, 19, -40) + petal(20.3, 19.8, 25)),
    "piano": (BLUE, mush("#fff", dy=-2.8, scale=.7) + '<rect y="16.5" width="24" height="7.5" fill="#fff"/>' + line("M6,16.5V24M12,16.5V24M18,16.5V24", "#8a959c", .7)
              + '<path d="M4.4,16.5h3.2v4.4h-3.2zM10.4,16.5h3.2v4.4h-3.2zM16.4,16.5h3.2v4.4h-3.2z" fill="#1c1c1c"/>'),
    "wobble": ("#58b7e6", mush("#fff", spots="#58b7e6", move="rotate(-16 12 12)", dy=-.4)
               + '<g transform="rotate(-16 12 12)"><rect x="4" y="10.2" width="7" height="5" rx="1.4" fill="#fff" stroke="#111" stroke-width="1.7"/><rect x="13" y="10.2" width="7" height="5" rx="1.4" fill="#fff" stroke="#111" stroke-width="1.7"/><path d="M11,12h2" stroke="#111" stroke-width="1.7"/></g>'),
    "speed": ("#15161c", mush("#fff", stem="#fff", spots="#e63946", move="skewX(-14) translate(5 0)", scale=.7, dx=1.5) + line("M1.5,6H6.5M.8,11H4.5M1.5,16H7M3,20.5H8.5", "#e63946", 1.5)),
    "jazz": ("#22335c", mush("#ffc861", spots="#22335c", scale=.7, dx=-2, dy=1.6) + note(18.4, 11, "#fff", 1.15)),
    "crayon": ("#fffdf4", mush("#ff4d4d", stem="#ffb52e", spots=["#ffd93b", "#3fa7ff", "#5ccb4a"]) + line("M1.8,21.5Q3.8,19 5.8,21.3M18.2,21.3Q20.2,19 22.2,21.5", "#3cb043", 1.6)),
    "notes": ("#6fae45", '<rect y="19.5" width="24" height="4.5" fill="#7a5233"/>' + pixel_mushroom()),
    "swamp": ("#6b7f2a", line("M7,6.5L4.3,3.7M17,6.5L19.7,3.7", "#b6d334", 2.3) + dot(4.1, 3.4, 1.9, "#b6d334") + dot(19.9, 3.4, 1.9, "#b6d334") + mush("#b6d334", spots="#6b7f2a", dy=1.4, scale=.76)),
    "pulse": ("#e8445a", '<circle cx="12" cy="12" r="10" fill="none" stroke="#fff" stroke-width="1.5"/>' + mush("#fff", spots="#e8445a", scale=.56)),
    "parchment": ("#e6cf9b", line("M1.7,1.7H22.3V22.3H1.7Z", "#a87b3a", 1.3) + mush("#7a4a1e", spots="#e6cf9b", scale=.7)),
    "twinkle": ("#e9c49a", dot(5.7, 5.7, 2.9, "#a9713f") + dot(18.3, 5.7, 2.9, "#a9713f") + dot(5.7, 5.7, 1.4, "#e9c49a") + dot(18.3, 5.7, 1.4, "#e9c49a") + mush("#a9713f", spots="#fff3dc", dy=1, scale=.76)),
    "shake": ("#000", '<g transform="translate(2.88 1.7) scale(.76)">' + dot(7, 10, 2.2, "#000") + f'<path d="{D.split("M15,15")[0]}" fill="#fff"/></g>' + '<path d="M12,21.7L7.3,17.2A2.75,2.75 0 0,1 12,14.1A2.75,2.75 0 0,1 16.7,17.2Z" fill="#ff1f1f"/>'),
    "disco": ("#222", mush("#ff5fc4", stem="#ffd23f", spots=["#ffd23f", "#4be1ff", "#7dff8a"])),
    "glitch": ("#1c1c1c", '<g transform="translate(2.208 2.208) scale(.816)"><path d="M12,2A10,10 0 0,1 22,12A2,2 0 0,1 20,14H4A2,2 0 0,1 2,12A10,10 0 0,1 12,2Z" fill="#ff8a1f"/><path d="M15,15L16.27,19.45Q16.6,22 14.35,22H9.65Q7.4,22 7.73,19.45L9,15Z" fill="#ffd9a3"/>'
               '<path d="M5.5,8.8L9.8,6.3V9.7ZM18.5,8.8L14.2,6.3V9.7ZM5.2,10.9L8,12L10,10.9L12,12L14,10.9L16,12L18.8,10.9Q17,13.2 12,13.2T5.2,10.9Z" fill="#1c1c1c"/></g>'),
    "confetti": (BLUE, mush("#fff", spots=BLUE, dy=2, scale=.72) + '<path d="M12,.8L15.8,8.3Q12,9.8 8.2,8.3Z" fill="#e8445a"/>' + dot(12, 1.5, 1.3, "#ffd23f")
                 + "".join(f'<rect x="{x}" y="{y}" width="2.6" height="1.7" transform="rotate({a} {x} {y})" fill="{c}"/>' for x, y, a, c in
                           ((2.5, 3, 30, "#ffd23f"), (19.5, 2.5, -35, "#ffd23f"), (1.5, 10, -30, "#e8445a"), (21, 9, 40, "#4cc46e"), (3, 19, 20, "#4cc46e"), (19, 20, -20, "#a65fd8")))),
}


def svg(name):
    back, art = DAYS[name]
    return (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><defs><clipPath id="t"><rect width="24" height="24" rx="4.5"/></clipPath></defs>'
            f'<g clip-path="url(#t)"><rect width="24" height="24" fill="{back}"/>{art}</g></svg>')


if __name__ == "__main__":
    out = sys.argv[1] if len(sys.argv) > 1 else os.path.join(HERE, "..", "shop", "day-icons")
    os.makedirs(out, exist_ok=True)
    for name in DAYS:
        subprocess.run(["rsvg-convert", "-w", "64", "-h", "64", "-o", os.path.join(out, name + ".png")], input=svg(name).encode(), check=True)
    print(len(DAYS), "icons in", os.path.normpath(out))
