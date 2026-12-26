#!/bin/sh
# build.sh: compile Hammerfest for the Wii into hammerfest.swf (Motion Twin's own compiler, 32-bit, in a container)
cd "$(dirname "$(realpath "$0")")" || exit 1
for s in _loader _gfx _anims _sounds _ending intro; do python3 -I -c "
import sys,zlib
d=open('swf/$s.swf','rb').read(); open('build/$s.swf','wb').write(b'FWS'+d[3:8]+zlib.decompress(d[8:]) if d[:3]==b'CWS' else d)"; done
python3 ../clipswf.py build/intro.swf build/introclip.swf intro || exit 1
rm -f build/out.swf; docker run --rm --network none -u "$(id -u):$(id -g)" -v "$PWD/mt:/m:ro" -v "$PWD:/w" -w /w/build -e PATH=/m:/usr/bin:/bin kk-haxe /m/swfmake
[ -s build/out.swf ] && python3 -I ../startswf.py swf/loader.swf build/out.swf hammerfest.swf tune_music=sfx/music.mp3 tune_boss=sfx/boss.mp3 tune_hurry=sfx/hurryUp.mp3 && ls -la hammerfest.swf
