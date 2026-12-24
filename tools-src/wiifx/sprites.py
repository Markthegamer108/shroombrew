"""Draws shop/wiifx/notes.png, the music notes the console can't write itself.

shop/fx.js writes its falling notes with canvas fillText ("\\u266A" for even
particles, "\\u266B" for odd ones) in Math.round(r)px Arial, r 14..22, colour
rgba(52,190,237,.8). The Wii Shop Channel's Opera 9.30 has no fillText, so
shop/wiifx-shim.js draws these instead: cells of 24x26, the text origin at
(1, 21) on the baseline, one column per size (14..22), the even particles'
glyph in the first row and the odd ones' in the second.
Liberation Sans has Arial's metrics. Run: python3 -I sprites.py OUTDIR
(needs Pillow and numpy).
"""
import os
import sys

import numpy as np
from PIL import Image, ImageDraw, ImageFont

FONT = "/usr/share/fonts/liberation/LiberationSans-Regular.ttf"
SS = 8  # supersampling for anti-aliased edges, like the canvas
W, H, X, BASE = 24, 26, 1, 21


def main(out):
    os.makedirs(out, exist_ok=True)
    sheet = np.zeros((2 * H, 9 * W, 4))
    for row, glyph in enumerate(("♪", "♫")):
        for col, size in enumerate(range(14, 23)):
            mask = Image.new("L", (W * SS, H * SS), 0)
            ImageDraw.Draw(mask).text((X * SS, BASE * SS), glyph, font=ImageFont.truetype(FONT, size * SS), fill=255, anchor="ls")
            box = mask.getbbox()
            assert box and box[1] > 0 and box[2] < W * SS and box[3] < H * SS, (glyph, size, box)
            cell = sheet[row * H:(row + 1) * H, col * W:(col + 1) * W]
            cell[..., :3] = (52, 190, 237)
            cell[..., 3] = 255 * 0.8 * np.asarray(mask.resize((W, H), Image.BOX), float) / 255
    Image.fromarray(np.rint(sheet).astype(np.uint8), "RGBA").save(os.path.join(out, "notes.png"), optimize=True)


main(sys.argv[1])
