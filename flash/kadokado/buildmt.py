"""buildmt.py FOLDER ID [NAME POINTER(0/1) HOW]: build a KadoKado game written in Motion Types into swf/ID.swf"""
import re, subprocess, sys, pathlib, json, zlib, os
os.chdir(pathlib.Path(__file__).resolve().parent)
f, i = sys.argv[1:3]; g = pathlib.Path('games')/f; d = pathlib.Path('setup')/i; d.mkdir(parents=True, exist_ok=True)
src = 'src' if (g/'src').is_dir() else 'class'
if len(sys.argv) > 3 or not (d/'Setup.mt').exists():
    name, p, how = (sys.argv[3:6] if len(sys.argv) > 5 else (f, '1', ''))
    L = []; w = pathlib.Path('tmp')/('mt-' + i); w.mkdir(parents=True, exist_ok=True)
    def run(*a): return subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-u', f'{os.getuid()}:{os.getgid()}', '-v', f'{os.getcwd()}/mt:/m:ro', '-v', f'{os.getcwd()}:/w', '-w', f'/w/games/{f}', 'kk-haxe', *a], capture_output=True, text=True, errors='replace')
    # which classes the game really uses: compile it alone first
    r = run('/m/mtypes', '-cp', '/m/flash7', '-cp', '/m/lib', '-cp', src, '-cp', '/w/mtnative', '-as', f'/w/tmp/mt-{i}/alone.as', 'Manager.mt')
    if not (w/'alone.as').exists(): print('alone:', (r.stdout + r.stderr)[:600]); sys.exit(1)
    used = {pathlib.PurePath(u).relative_to(src).with_suffix('').as_posix().replace('/', '.') for u in re.findall(r'// Code generated from (\S+)', (w/'alone.as').read_text('latin1')) if u.startswith(src + '/')}
    for x in sorted((g/src).rglob('*.mt')):
        t = re.sub(r'/\*.*?\*/|//[^\n]*', '', x.read_text('latin1'), flags=re.S)
        if x.stem == 'Manager' or not re.search(r'\bclass\s+' + re.escape(x.stem) + r'\b(?!\s*<)', t): continue
        c = '.'.join(x.relative_to(g/src).with_suffix('').parts)
        if c not in used: continue
        for v in re.findall(r'static\s+(?:public\s+|private\s+|volatile\s+)*var\s+(\w+)', t) + re.findall(r'(?:public|private|volatile)\s+static\s+(?:volatile\s+)?var\s+(\w+)', t):
            L.append('{c : Std.cast(%s), f : "%s", v : null}' % (c, v))
    (d/'Setup.mt').write_text('class Setup {\n\tstatic var NAME = %s;\n\tstatic var SAVE = %s;\n\tstatic var HOW = %s;\n\tstatic var POINTER = %s;\n\tstatic function list() : Array<{c : Setup, f : String, v : Setup}> {\n\t\treturn [%s];\n\t}\n}\n' % (json.dumps(name), json.dumps(i), json.dumps(how.replace('\\n', '\n')), 'true' if p == '1' else 'false', ',\n\t\t\t'.join(dict.fromkeys(L))))
x = next(g.glob('*swfmake.xml')).read_text('latin1'); w = pathlib.Path('tmp')/('mt-' + i); w.mkdir(exist_ok=True)
inc = []
for n in re.findall(r'<include file="([^"]+)"', x):
    b = (g/n).read_bytes(); q = w/pathlib.Path(n).name
    q.write_bytes(b'FWS' + b[3:8] + zlib.decompress(b[8:]) if b[:3] == b'CWS' else b); inc.append(q.name)
order = lambda s: re.findall(r'<classpath value="([^"]+)"', s)
(w/'swfmake.xml').write_text('<swf>\n<mtypes file="code.swf">\n' + ''.join(f'<classpath value="{c}"/>\n' for c in ('/m/flash7', '/m/lib', f'/w/games/{f}/{src}', f'/w/setup/{i}', '/w/wiimt', '/w/mtapi')) + '<file value="Manager.mt"/><file value="Wii.mt"/>\n</mtypes>\n<base file="code.swf" version="8" fps="40" width="300" height="320"/>\n' + ''.join(f'<include file="{n}" link="*"/>\n' for n in inc) + '<output file="out.swf"/>\n</swf>\n')
(w/'out.swf').unlink(missing_ok=True)
r = subprocess.run(['docker', 'run', '--rm', '--network', 'none', '-u', f'{os.getuid()}:{os.getgid()}', '-v', f'{os.getcwd()}/mt:/m:ro', '-v', f'{os.getcwd()}:/w', '-w', f'/w/tmp/mt-{i}', '-e', 'PATH=/m:/usr/bin:/bin', 'kk-haxe', '/m/swfmake'], capture_output=True, text=True, errors='replace')
o = w/'out.swf'
if not o.exists(): print((r.stdout + r.stderr)[:1500] or f'nothing, rc {r.returncode}'); sys.exit(1)
subprocess.run([sys.executable, '-I', '../startswf.py', '../hammerfest/swf/loader.swf', str(o), str(o)], check=True); b = o.read_bytes(); print('ok', len(b), 'v', b[3], (r.stdout + r.stderr)[:300]); (pathlib.Path('swf')/(i + '.swf')).write_bytes(b)
