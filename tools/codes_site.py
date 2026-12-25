"""codes_site.py LANGDIR: write the error codes for the website's checker, one lang/codes-xx.json per language:
{"rules": [code, first, last, ...], "text": {"101": "what it means and what helps", ...}}. English comes from
error_codes.json, the other languages from error_codes_lang/xx.txt (one "101 text" per line)."""
import json, pathlib, sys
root = pathlib.Path(__file__).resolve().parent.parent
codes = json.loads((root/'error_codes.json').read_text('utf8')); rules = []
for e in codes:
    for r in e['nintendo'].split():
        lo, _, hi = r.partition('-'); rules += [int(e['code'][3:]), int(lo), int(hi or lo)]
want = [e['code'][3:] for e in codes]
texts = {'en': {e['code'][3:]: e['what'] + ' ' + e['fix'] for e in codes}}
for f in (root/'error_codes_lang').glob('*.txt'):
    texts[f.stem] = dict(l.split(' ', 1) for l in f.read_text('utf8').splitlines() if l)
for lang, t in sorted(texts.items()):
    if sorted(t) != sorted(want): sys.exit('%s: missing or unknown %s' % (lang, sorted(set(t) ^ set(want))))
    (pathlib.Path(sys.argv[1])/('codes-%s.json' % lang)).write_text(json.dumps({'rules': rules, 'text': {c: t[c] for c in want}}, ensure_ascii=False, separators=(',', ':')) + '\n', 'utf8')
print(len(texts), 'languages,', len(want), 'codes')
