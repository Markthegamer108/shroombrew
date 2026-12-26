"""clipswf.py IN OUT NAME: make a movie's main timeline a library clip called NAME."""
import sys, struct, runpy, os
m = runpy.run_path(os.path.join(os.path.dirname(os.path.abspath(__file__)), 'startswf.py')); tag, tags, body = m['tag'], m['tags'], m['body']
v, b = body(sys.argv[1]); L = list(tags(b)); head = L[0][1]; ctl = (1, 4, 5, 12, 15, 18, 19, 26, 28, 43, 45, 70)
frames = sum(c == 1 for c, _ in L[1:]); sid = max(struct.unpack_from('<H', x)[0] for c, x in L[1:] if c in (2, 22, 32, 83, 39, 10, 11, 33, 37, 48, 75, 6, 21, 35, 20, 36, 14, 7, 34, 46, 84)) + 1
defs = b''.join(tag(c, x) for c, x in L[1:] if c not in ctl and c not in (0, 9, 56, 69))
spr = struct.pack('<HH', sid, frames) + b''.join(tag(c, x) for c, x in L[1:] if c in ctl) + b'\0\0'
names = b''.join(tag(c, x) for c, x in L[1:] if c == 56)
o = head[:-2] + b'\1\0' + defs + names + tag(39, spr) + tag(56, struct.pack('<HH', 1, sid) + sys.argv[3].encode() + b'\0') + tag(1, b'') + b'\0\0'
open(sys.argv[2], 'wb').write(b'FWS' + bytes([max(v, 6)]) + struct.pack('<I', len(o) + 8) + o)
