"""quadrikolor_gfx_text.py GFX_SWF: the French HUD labels of Quadrikolor live in gfx.swf, not in the code; swap them for English.

Run once on the original games/quadrikolor/swf/gfx.swf before building. The text stays inside the same records and uses
the same font glyphs, so gfx.swf keeps its size class. The old file is kept as gfx.swf.orig.
"""
import pathlib
import shutil
import struct
import sys
import zlib


class BR:
    def __init__(self, d, i=0):
        self.d = d
        self.i = i
        self.b = 0
        self.n = 0

    def ub(self, k):
        v = 0
        for _ in range(k):
            if self.n == 0:
                self.b = self.d[self.i]
                self.i += 1
                self.n = 8
            v = (v << 1) | ((self.b >> (self.n - 1)) & 1)
            self.n -= 1
        return v

    def sb(self, k):
        v = self.ub(k)
        if k and (v >> (k - 1)):
            v -= 1 << k
        return v

    def align(self):
        self.n = 0

    def rect(self):
        nb = self.ub(5)
        return [self.sb(nb) for _ in range(4)]

    def matrix(self):
        if self.ub(1):
            nb = self.ub(5)
            self.sb(nb)
            self.sb(nb)
        if self.ub(1):
            nb = self.ub(5)
            self.sb(nb)
            self.sb(nb)
        nb = self.ub(5)
        self.sb(nb)
        self.sb(nb)


def load(p):
    d = p.read_bytes()
    if d[:3] == b"CWS":
        return b"FWS" + d[3:8] + zlib.decompress(d[8:]), True
    return d, False


def parse_tags(d):
    br = BR(d, 8)
    br.rect()
    br.align()
    i = br.i + 4
    out = []
    while i + 2 <= len(d):
        v = struct.unpack_from("<H", d, i)[0]
        i += 2
        code = v >> 6
        ln = v & 63
        if ln == 63:
            ln = struct.unpack_from("<I", d, i)[0]
            i += 4
        out.append((code, i, ln))
        i += ln
    return out


def parse_text(t):
    cid = struct.unpack_from("<H", t, 0)[0]
    br = BR(t, 2)
    br.rect()
    br.align()
    br.matrix()
    br.align()
    gb = br.ub(8)
    ab = br.ub(8)
    recs = []
    start = br.i
    while br.i < len(t):
        rt = br.ub(1)
        if rt == 0:
            break
        br.ub(3)
        hf = br.ub(1)
        hc = br.ub(1)
        hy = br.ub(1)
        hx = br.ub(1)
        br.align()
        i = br.i
        r = {"hf": hf, "hc": hc, "hy": hy, "hx": hx}
        if hf:
            r["font"] = struct.unpack_from("<H", t, i)[0]
            i += 2
        if hc:
            r["color"] = t[i:i + 3].hex()
            i += 3
        if hx:
            r["x"] = struct.unpack_from("<h", t, i)[0]
            i += 2
        if hy:
            r["y"] = struct.unpack_from("<h", t, i)[0]
            i += 2
        if hf:
            r["size"] = struct.unpack_from("<H", t, i)[0]
            i += 2
        r["count_off"] = i
        n = t[i]
        i += 1
        r["glyphs"] = []
        br.i = i
        br.b = 0
        br.n = 0
        for _ in range(n):
            gi = br.ub(gb) if gb else 0
            ad = br.sb(ab) if ab else 0
            r["glyphs"].append((gi, ad))
        i = br.i + (1 if br.n else 0)
        br.i = i
        br.b = 0
        br.n = 0
        recs.append(r)
    return dict(cid=cid, gb=gb, ab=ab, recs=recs)


def pack_bits(vals, gb, ab):
    bits = ""
    for gi, ad in vals:
        bits += format(gi & ((1 << gb) - 1), "0%db" % gb)
        if ab:
            bits += format(ad & ((1 << ab) - 1), "0%db" % ab)
    while len(bits) % 8:
        bits += "0"
    b = bytes(int(bits[k:k + 8], 2) for k in range(0, len(bits), 8))
    return b + b"\x00"


# English label for each DefineText character ID: text, font id, font height.
REPL = {
    146: ("x2 RAIL x2", 141, 220),
    147: ("x3 D.RAIL x3", 141, 220),
    148: ("x4 T.RAIL x4", 141, 220),
    149: ("IDEAL 5000", 141, 220),
    157: ("LITRES", 156, 200),
    160: ("IMPACT", 156, 200),
}


def main():
    if len(sys.argv) != 2:
        raise SystemExit("usage: quadrikolor_gfx_text.py games/quadrikolor/swf/gfx.swf")
    src = pathlib.Path(sys.argv[1])
    d, _comp = load(src)
    tags = parse_tags(d)
    fonts = {}
    for code, i, ln in tags:
        if code == 48:
            t = d[i:i + ln]
            nlen = t[4]
            j = 5 + nlen
            ng = struct.unpack_from("<H", t, j)[0]
            j += 2
            ot = j
            j += 2 * ng
            cp = ot + struct.unpack_from("<H", t, j)[0]
            if ng:
                codes = [struct.unpack_from("<H", t, cp + 2 * k)[0] for k in range(ng)]
                fonts[t[0] | (t[1] << 8)] = (t[5:5 + nlen - 1].decode(), codes)
    advances = {}
    texts = {}
    for code, i, ln in tags:
        if code == 11:
            pt = parse_text(d[i:i + ln])
            texts[pt["cid"]] = (i, ln, pt)
            for r in pt["recs"]:
                f = fonts.get(r.get("font"))
                if not f:
                    continue
                for gi, a in r["glyphs"]:
                    if gi < len(f[1]):
                        advances.setdefault(r["font"], {}).setdefault(f[1][gi], a)
    new = {}
    for cid, (word, fontid, size) in REPL.items():
        i, ln, pt = texts[cid]
        if len(pt["recs"]) != 1:
            raise SystemExit("unexpected text layout in %d" % cid)
        r = pt["recs"][0]
        if r.get("font") != fontid or r.get("size") != size:
            raise SystemExit("unexpected font in %d" % cid)
        codes = fonts[fontid][1]
        gi_map = {c: idx for idx, c in enumerate(codes)}
        av = advances[fontid]
        vals = []
        for ch in word:
            o = ord(ch)
            if o not in gi_map or o not in av:
                raise SystemExit("glyph missing for %r in %d" % (ch, cid))
            vals.append((gi_map[o], av[o]))
        tag = d[i:i + ln]
        prefix = bytearray(tag[:r["count_off"] + 1])
        prefix[-1] = len(word)
        payload = bytes(prefix) + pack_bits(vals, pt["gb"], pt["ab"])
        check = parse_text(payload)
        rr = check["recs"][0]
        got = "".join(chr(fonts[fontid][1][g]) for g, _a in rr["glyphs"])
        if got != word or rr.get("x") != r.get("x") or rr.get("y") != r.get("y") or rr.get("color") != r.get("color"):
            raise SystemExit("rebuild check failed for %d: %r" % (cid, got))
        new[cid] = payload
    br = BR(d, 8)
    br.rect()
    br.align()
    first = br.i + 4
    out = bytearray(d[:first])
    prev = first
    for code, i, ln in tags:
        hlen = i - prev
        content = d[i:i + ln]
        if code == 11:
            cid = struct.unpack_from("<H", content, 0)[0]
            if cid in new:
                content = new[cid]
        n = len(content)
        if hlen == 6 or n >= 63:
            out += struct.pack("<HI", (code << 6) | 63, n)
        else:
            out += struct.pack("<H", (code << 6) | n)
        out += content
        prev = i + ln
    struct.pack_into("<I", out, 4, len(out))
    if not pathlib.Path(str(src) + ".orig").exists():
        shutil.copy2(src, str(src) + ".orig")
    src.write_bytes(bytes(out))
    print("wrote", src, len(out), "bytes")


if __name__ == "__main__":
    main()
