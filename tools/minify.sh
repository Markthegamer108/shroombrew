#!/bin/sh
# Makes shop/min from the shop's own console scripts: comments and spacing
# removed, nothing else. Do not let terser rewrite code (-c, -m): Opera 9.30
# then stops at the first script and the shop ends in 209601. Run it after
# every change to them (TestSmallScriptsAreCurrent fails otherwise).
# Needs terser 5: TERSER=/path/to/terser tools/minify.sh
set -e; cd "$(dirname "$0")/../shop"; mkdir -p min; T=$(mktemp -d)
for f in wiifx-shim.js fx.js wiifx.js wiifx-bgm.js; do cat $f; echo; done > "$T/wiifx.js"; cp compat.js "$T/compat.js"
for f in wiifx compat; do
  "${TERSER:-terser}" "$T/$f.js" --ie8 --ecma 5 -f ecma=5,ie8=true,ascii_only=true,semicolons=false,keep_quoted_props=true,braces=true -o "$T/$f.min"
  { echo "// from $(sha1sum "$T/$f.js" | cut -c1-40)"; cat "$T/$f.min"; } > min/$f.js
done
rm -rf "$T"
