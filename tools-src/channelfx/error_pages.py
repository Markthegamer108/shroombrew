"""Puts Shroombrew's error codes on the error screens inside the Wii Shop
Channel (content 2, "arc"): they show SB-... with Nintendo's number small after
it, and shroombrew.org/support instead of support.nintendo.com.

The screens are web pages in arc/error/html; the channel itself is not changed.
Run: python3 -I error_pages.py IN.u8 OUT.u8
"""
import pathlib, re, struct, sys

ROOT = pathlib.Path(__file__).resolve().parent.parent.parent
CODES = re.search(r'function sbCode\(n\)\{[^\r\n]*', (ROOT/'shop/archive/native-download.js').read_text('utf8'))[0]
SCRIPT = ('\r\n// Shroombrew\'s error codes (tools/errorcodes.py)\r\n' + CODES + '\r\n'
          'function sbError(t){return String(t).replace(/\\d{5,6}/,function(n){return sbCode(n);});}\r\n'
          'function sbText(t){return String(t).replace("support.nintendo.com","shroombrew.org/support");}\r\n')
LINES = [(r'(document\.write(?:ln)?\( )((?:shop\.errCode|nwc24\.errCodeWithLabel))( \))', r'\1sbError( \2 )\3'),
         (r'(document\.write(?:ln)?\( )((?:shop|nwc24)\.errMsg)( \))', r'\1sbText( \2 )\3')]


def patch(path, data):
    if not path.startswith('arc/error/html/'): return data
    t = data.decode('utf8')
    if path.endswith('/common.js'): return (t.rstrip('\r\n') + SCRIPT).encode('utf8')
    if path.endswith('.html'):
        n = 0
        for a, b in LINES:
            t, k = re.subn(a, b, t); n += k
        if n and 'common.js' not in t: sys.exit(path + ' does not load common.js')
        print(path, n)
    return t.encode('utf8')


def main(src, dst):
    b = open(src, 'rb').read()
    magic, root, _, start = struct.unpack('>IIII', b[:16])
    assert magic == 0x55AA382D
    n = struct.unpack_from('>I', b, root + 8)[0]
    nodes = [list(struct.unpack_from('>III', b, root + 12 * i)) for i in range(n)]
    names = root + 12 * n; out = bytearray(b[:start]); ends = [(n, '')]
    for i in range(1, n):
        while i >= ends[-1][0]: ends.pop()
        o = names + (nodes[i][0] & 0xFFFFFF); p = (ends[-1][1] + '/' if ends[-1][1] else '') + b[o:b.index(b'\0', o)].decode()
        if nodes[i][0] >> 24: ends.append((nodes[i][2], p)); continue
        data = patch(p, b[nodes[i][1]:nodes[i][1] + nodes[i][2]])
        out += b'\0' * (-len(out) % 32)
        nodes[i][1], nodes[i][2] = len(out), len(data); out += data
    for i in range(n): struct.pack_into('>III', out, root + 12 * i, *nodes[i])
    open(dst, 'wb').write(out); print(len(b), '->', len(out))


main(*sys.argv[1:])
