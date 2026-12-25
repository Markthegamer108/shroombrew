"""Makes the Shroombrew and Shroomba icons from logo.svg.

  python make_favicon.py OUTPUT_FOLDER      (needs rsvg-convert and Pillow)

The mushroom is "mushroom" from Material Design Icons, drawn by Austin Andrews
(2017), Apache License 2.0: https://github.com/Templarian/MaterialDesign
Its shape is unchanged. Shroombrew and Shroomba use the same icon.
"""
import io, os, re, subprocess, sys
from PIL import Image

BLUE, WHITE = "#34beed", "#ffffff"
HERE = os.path.dirname(os.path.abspath(__file__))
SHAPE = re.search(r'<path id="mushroom" d="([^"]+)"', open(os.path.join(HERE, "logo.svg")).read())[1]


def art(size, back, front, share, corner=0):
    """share: how much of the picture's width the 20 units wide mushroom takes."""
    scale = share * 24 / 20
    move = 12 - 12 * scale
    shape = f'<path transform="translate({move} {move}) scale({scale})" d="{SHAPE}" fill="{front}"/>'
    rect = f'<rect width="24" height="24" rx="{corner}" fill="{back}"/>' if back else ""
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">{rect}{shape}</svg>'
    png = subprocess.run(["rsvg-convert", "-w", str(size), "-h", str(size)], input=svg.encode(), stdout=subprocess.PIPE, check=True).stdout
    return Image.open(io.BytesIO(png)).convert("RGBA")


if __name__ == "__main__":
    out = sys.argv[1]
    os.makedirs(out, exist_ok=True)
    tab = lambda n: art(n, BLUE, WHITE, .80 if n < 48 else .68, 4.5)
    for n in (32, 192, 512):
        tab(n).save(f"{out}/favicon-{n}.png", optimize=True)
    sizes = [tab(n) for n in (16, 24, 32, 48, 64)]
    sizes[-1].save(f"{out}/favicon.ico", sizes=[i.size for i in sizes], append_images=sizes[:-1])
    art(180, BLUE, WHITE, .62).convert("RGB").save(f"{out}/apple-touch-icon.png", optimize=True)
    art(1024, BLUE, WHITE, .56).convert("RGB").save(f"{out}/server-icon.png", optimize=True)
    art(1024, None, BLUE, 20 / 24).save(f"{out}/mark.png", optimize=True)
