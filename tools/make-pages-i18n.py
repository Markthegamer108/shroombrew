#!/usr/bin/env python3
"""Turns tools-src/pages-i18n.txt into shop/pages-i18n.json, the dictionary for
Nintendo's original shop pages. Texts the website's lang/*.json or wii_i18n.go
already translate are taken from there; the text file wins.

make-pages-i18n.py LANGDIR [SEEN.json]   SEEN: {"text on a page": [pages]}"""
import json, os, re, sys
here = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
order = 'ja de fr es it nl ko zh-cn zh-tw pt'.split()
langdir = sys.argv[1]
norm = lambda s: re.sub(r'\s+', ' ', s.replace('\u2019', "'")).strip()
files = {l: json.load(open(f'{langdir}/{l}.json')) for l in ['en'] + order}
have = {}
rows = re.findall(r'^\trow\("[^"]+", (.*)\)\s*$', open(here + '/wii_i18n.go').read(), re.M)
for r in rows:
    v = json.loads('[' + r + ']')
    m = dict(zip('en ja de fr es it nl zh-cn zh-tw ko pt'.split(), v))
    have[norm(m.pop('en'))] = m
for k, en in files['en'].items():
    if '{' not in en and '<' not in en:
        have[norm(en)] = {l: files[l][k] for l in order if files[l].get(k)}
low = {k.lower(): v for k, v in have.items()}
out = {l: {'t': {}, 'p': []} for l in order}
seen = json.load(open(sys.argv[2])) if len(sys.argv) > 2 else {}
keep = here + '/tools-src/pages-i18n-shared.txt'  # texts found on the pages that the shop's own dictionary covers
if seen:
    open(keep, 'w').write('\n'.join(sorted({norm(s) for s in seen if norm(s) in have or norm(s).lower() in low})) + '\n')
for s in open(keep).read().splitlines():
    for l, t in (have.get(s) or low.get(s.lower(), {})).items():
        if t and norm(t) != s: out[l]['t'][s] = t
for line in open(here + '/tools-src/pages-i18n.txt'):
    if line.startswith('#') or not line.strip(): continue
    c = [x.strip() for x in line.rstrip('\n').split(' | ')]
    if len(c) != 11: sys.exit(f'{len(c)} columns: {line[:60]}')
    for l, t in zip(order, c[1:]):
        if set(re.findall(r'{\w+}', c[0])) - {'{date}'} - set(re.findall(r'{\w+}', t)): sys.exit(f'{l}: placeholder missing: {t}')
        if '{' in c[0]: out[l]['p'].append([norm(c[0]), t])
        else: out[l]['t'][norm(c[0])] = t
for l in order: out[l]['p'].sort(key=lambda p: -len(p[0]))
json.dump(out, open(here + '/shop/pages-i18n.json', 'w'), ensure_ascii=False, indent=0, sort_keys=True)
print({l: (len(out[l]['t']), len(out[l]['p'])) for l in order})
known = {norm(x.split(' | ')[0]) for x in open(here + '/tools-src/pages-i18n.txt')}
if '-v' in sys.argv: print('\n'.join(sorted(s for s in seen if norm(s) not in out['de']['t'] and norm(s) not in known and len(s) < 90)))
