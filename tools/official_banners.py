"""official_banners.py FWD_DIR FORWARDERS.json OUT_DIR
Takes the channel art (first content: banner, icon and sound) out of the authors' own
channels and writes OUT_DIR/<slug>.bnr plus the list for the shop (official_channels.json)."""
import sys, os, json, struct, hashlib, subprocess
fwd, listing, out = sys.argv[1:4]
KEY = bytes.fromhex('ebe42a225e8593e448d9c5457381aaf7')
al = lambda n: (n + 63) & ~63
def dec(key, iv, data):
    return subprocess.run(['openssl', 'enc', '-d', '-aes-128-cbc', '-nopad', '-K', key.hex(), '-iv', iv.hex()], input=data, capture_output=True, check=True).stdout
def content0(d):
    h, _, cert, crl, tik, tmd, data, foot = struct.unpack('>8I', d[:32]); p = al(h) + al(cert) + al(crl); t = d[p:p + tik]; p += al(tik); m = d[p:p + tmd]; p += al(tmd)
    tid = t[0x1dc:0x1e4]; key = dec(KEY, tid + bytes(8), t[0x1bf:0x1cf]); ver = struct.unpack('>H', m[0x1dc:0x1de])[0]
    for i in range(struct.unpack('>H', m[0x1de:0x1e0])[0]):
        cid, idx, typ, size = struct.unpack('>IHHQ', m[0x1e4 + i * 36:0x1e4 + i * 36 + 16]); enc = d[p:p + ((size + 15) & ~15)]; p += al(size)
        if idx == 0:
            c = dec(key, struct.pack('>H', idx) + bytes(14), enc)[:size]
            if hashlib.sha1(c).digest() != m[0x1e4 + i * 36 + 16:0x1e4 + i * 36 + 36]: return tid.hex(), ver, None
            return tid.hex(), ver, c
wads = {}
for r, _, fs in os.walk(fwd):
    for f in fs:
        if f.lower().endswith('.wad'):
            d = open(os.path.join(r, f), 'rb').read()
            try: t, v, c = content0(d)
            except Exception as e: print('skip', f, repr(e)[:80]); continue
            if c: wads.setdefault(t, []).append((v, os.path.join(r, f), hashlib.sha256(d).hexdigest(), c))
os.makedirs(out, exist_ok=True); res = {}
for a in json.load(open(listing)):
    if a.get('status') not in ('official', 'endorsed') or a.get('kind') not in ('forwarder', 'full_app') or 'installer' in a['slug']: continue
    c = wads.get((a.get('title_id') or '').lower(), []); shas = {str(v).lower() for v in json.dumps(a).replace('"', ' ').split()}
    c = [x for x in c if x[2] in shas] or c
    if not c: print('NO WAD', a['slug'], a.get('title_id')); continue
    v, path, sha, b = max(c, key=lambda x: x[0]); at = b.find(b'IMET')
    n = b[at + 0x1c + 84:at + 0x1c + 84 + 84].decode('utf-16-be').replace('\0', ' ').strip()
    print(a['slug'], a['title_id_ascii'], len(b), 'IMET', hex(at), repr(n), '%d wads' % len({x[2] for x in c})); open(f'{out}/{a["slug"]}.bnr', 'wb').write(b)
    res[a['slug']] = dict(source=a.get('wad_url') or a.get('container_url') or a.get('download_url'), wad_sha256=sha, size=len(b), sha256=hashlib.sha256(b).hexdigest())
json.dump(res, open(out + '/official_channels.json', 'w'), indent=1, sort_keys=True); print(len(res))
