"""setup.py FOLDER ID NAME POINTER(0/1) "HOW": write setup/ID/Setup.hx for a game in games/FOLDER"""
import re, sys, pathlib, json
f, i, n, p, how = sys.argv[1:6]
src = pathlib.Path('games')/f/'src'; names = []
for x in sorted(src.rglob('*.hx')):
    t = re.sub(r'/\*.*?\*/|//[^\n]*', '', x.read_text('latin1'), flags=re.S)
    m = re.search(r'^\s*package\s+([\w.]+)\s*;', t, re.M); pk = m[1] + '.' if m else ''
    if x.stem in ('Manager', 'KKApi'): continue
    if re.search(r'\bclass\s+' + re.escape(x.stem) + r'\b(?!\s*<)', t) and re.search(r'static\s+(public\s+)?var', t): names.append(pk + x.stem)
d = pathlib.Path('setup')/i; d.mkdir(parents=True, exist_ok=True)
(d/'Setup.hx').write_text('class Setup {\n\tpublic static var NAME = %s;\n\tpublic static var SAVE = %s;\n\tpublic static var HOW = %s;\n\tpublic static var POINTER = %s;\n\tpublic static function classes() : Array<Class<Dynamic>> {\n\t\treturn [%s];\n\t}\n}\n' % (json.dumps(n), json.dumps(i), json.dumps(how.replace('\\n', '\n')), 'true' if p == '1' else 'false', ', '.join('cast ' + x for x in names + ['mt.bumdum.Sprite'])))
