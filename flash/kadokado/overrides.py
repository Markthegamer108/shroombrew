"""overrides.py FOLDER SETUP: build; where Haxe 2.10 wants the word 'override' that older versions did not need, add it and build again."""
import re, subprocess, sys
for _ in range(15):
    r = subprocess.run(['./build.sh', *sys.argv[1:3]], capture_output=True, text=True); out = r.stdout + r.stderr
    hits = set(re.findall(r'^(\S.*?\.hx):(\d+): .*should be declared with .override', out, re.M))
    if not hits: print(out[:3000] or 'ok'); break
    for f, n in hits:
        L = open(f, encoding='utf8', errors='surrogateescape', newline='').read().split('\n'); i = int(n) - 1
        while 'function' not in L[i]: i += 1
        if 'override' not in L[i]: L[i] = re.sub(r'((?:public |private |inline )*)function', r'override \1function', L[i], count=1)
        open(f, 'w', encoding='utf8', errors='surrogateescape', newline='').write('\n'.join(L))
    print('added override:', len(hits))
