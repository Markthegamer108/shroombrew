"""startswf.py LOADER IN OUT [NAME=FILE.mp3...]: put Motion Twin's standard library (from Hammerfest's own loader movie) in front of the
game's code, and call Wii.first() after it. The web page's loader used to do both."""
import sys, struct, zlib
def body(p):
    d = open(p, 'rb').read(); return d[3], zlib.decompress(d[8:]) if d[:3] == b'CWS' else d[8:]
def tags(b):
    o = (5 + 4 * (b[0] >> 3) + 7) // 8 + 4; yield None, b[:o]
    while o < len(b):
        h, = struct.unpack_from('<H', b, o); c, l, q = h >> 6, h & 63, o + 2
        if l == 63: l, = struct.unpack_from('<I', b, q); q += 4
        yield c, b[q:q + l]; o = q + l
        if c == 0: return
def tag(c, x): return struct.pack('<HI', c << 6 | 63, len(x)) + x
def push(*s): p = b''.join(x if isinstance(x, bytes) else b'\0' + x.encode() + b'\0' for x in s); return b'\x96' + struct.pack('<H', len(p)) + p
def call(cls, fn, this=False):  # cls.fn() or cls.fn(this)
    a = (push('this') + b'\x1c' if this else b'') + push(b'\7' + struct.pack('<i', int(this)), cls) + b'\x1c' + push(fn) + b'\x52\x17\0'
    return tag(12, a)
def lib(loader):
    L = list(tags(body(loader)[1])); sid = next(x[2:4] for c, x in L if c == 56 and x[4:].startswith(b'__Packages.StdInc\0'))
    return [(c, x) for c, x in L if (c == 39 and x[:2] == sid) or (c == 59 and x[:2] == sid) or (c == 56 and x[2:4] == sid)]
def sound(name, path, sid):  # an MP3 as a library sound
    d = open(path, 'rb').read(); o = 0; out = []; n = 0
    if d[:3] == b'ID3': o = 10 + sum((d[6 + i] & 127) << 7 * (3 - i) for i in range(4))
    while o + 4 < len(d):
        h = int.from_bytes(d[o:o + 4], 'big')
        if h >> 21 != 0x7ff: o += 1; continue
        v2 = (h >> 19 & 3) != 3; br = (([0,8,16,24,32,40,48,56,64,80,96,112,128,144,160] if v2 else [0,32,40,48,56,64,80,96,112,128,160,192,224,256,320]) + [0])[h >> 12 & 15]; sr = ([22050, 24000, 16000, 1] if v2 else [44100, 48000, 32000, 1])[h >> 10 & 3]
        if not br: o += 1; continue
        l = (72 if v2 else 144) * br * 1000 // sr + (h >> 9 & 1); out.append(d[o:o + l]); o += l; n += 576 if v2 else 1152; st = (h >> 6 & 3) != 3
    x = struct.pack('<HBIh', sid, 2 << 4 | (2 if v2 else 3) << 2 | 2 | st, n, 0) + b''.join(out)
    return tag(14, x) + tag(56, struct.pack('<HH', 1, sid) + name.encode() + b'\0')
def go(loader, src, dst, *mp3):
    v, b = body(src); L = list(tags(b)); out = [L[0][1]]; names = b''.join(x for c, x in L[1:] if c == 56); add = []
    if b'__Packages.StdInc\0' not in names:
        used = max([struct.unpack_from('<H', x)[0] for c, x in L[1:] if c in (2, 22, 32, 83, 39, 10, 11, 33, 37, 48, 75, 6, 21, 35, 20, 36, 14, 7, 34, 46, 84)] or [0]); new = struct.pack('<H', used + 1)
        for c, x in lib(loader): add.append(tag(c, x[:2] + new + x[4:] if c == 56 else new + x[2:]))
    sid = max(struct.unpack_from('<H', x)[0] for c, x in L[1:] if c in (2, 22, 32, 83, 39, 10, 11, 33, 37, 48, 75, 6, 21, 35, 20, 36, 14, 7, 34, 46, 84)) + 2
    for i, m in enumerate(mp3): add.append(sound(m.split('=')[0], m.split('=')[1], sid + i))
    first = True
    for c, x in L[1:]:
        if c == 12 and first: out += add + [call('StdInc', 'init', True)]; first = False
        if c == 1: out.append(call('Wii', 'first'))
        if c == 9: x = b'\0\0\0'  # black around the picture
        out.append(tag(c, x) if c else b'\0\0')
    b = b''.join(out); open(dst, 'wb').write(b'FWS' + bytes([v]) + struct.pack('<I', len(b) + 8) + b)
if __name__ == '__main__': go(*sys.argv[1:])
