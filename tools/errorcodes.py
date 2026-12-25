"""errorcodes.py: write the sbCode() line made from error_codes.json into every script that shows an error number.

sbCode(209600) gives 'SB-401 <span ...>(209600)</span>'. The first entry of the list that names the number wins.
Usage: python3 -I tools/errorcodes.py [more files with an sbCode line]
"""
import json, pathlib, re, sys
root = pathlib.Path(__file__).resolve().parent.parent
rules = []
for e in json.loads((root/'error_codes.json').read_text()):
    for r in e['nintendo'].split():
        lo, _, hi = r.partition('-')
        rules += [int(e['code'][3:]), int(lo), int(hi or lo)]
line = ('function sbCode(n){var r=[%s],i,c=900;if(!/^\\d+$/.test(n))return n;for(i=0;i<r.length;i+=3){if(+n>=r[i+1]&&+n<=r[i+2]){c=r[i];break;}}'
        'return "SB-"+c+\' <span style="font-size:14px">(\'+n+")</span>";}' % ','.join(map(str, rules)))
for f in [root/'wii-site/oss/oss/common/js/error.js', root/'shop/archive/native-download.js'] + [p for p in [root.parent.parent/'shop-dump-build/site/oss/oss/common/js/error.js'] if p.exists()] + [pathlib.Path(a) for a in sys.argv[1:]]:
    b = f.read_bytes().decode('utf8')
    new, n = re.subn(r'function sbCode\(n\)\{[^\r\n]*', lambda m: line, b)
    if n != 1: sys.exit('%s has %d sbCode lines, expected 1' % (f, n))
    f.write_bytes(new.encode('utf8'))
print(len(line), 'characters')
