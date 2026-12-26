#!/bin/sh
# build.sh FOLDER SETUP: compile a KadoKado game for the Wii into swf/SETUP.swf (Haxe 2.10, 32-bit, in a container)
cd "$(dirname "$(realpath "$0")")" || exit 1; mkdir -p tmp
python3 -I - "games/$1/swf/gfx.swf" "tmp/$2-gfx.swf" <<'P'
import sys, zlib
d = open(sys.argv[1], 'rb').read()  # Haxe 2 can't read the packed file
open(sys.argv[2], 'wb').write(b'FWS' + d[3:8] + zlib.decompress(d[8:]) if d[:3] == b'CWS' else d)
P
docker run --rm --network none -u "$(id -u):$(id -g)" -v "$PWD:/w" -w /w -e HAXE_LIBRARY_PATH=/w/haxe/std:. kk-haxe \
 /w/haxe/haxe -cp libs -cp "games/$1/src" -cp "setup/$2" -cp wii -main Manager -swf "swf/$2.swf" -swf-lib "tmp/$2-gfx.swf" -swf-version 8 -swf-header 300:320:40:000000 --flash-strict -D prod -D no-swf-compress
