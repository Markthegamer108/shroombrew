#!/bin/bash
# buildlist.sh [ID...]: build the games in games.list (all, or only these)
cd "$(dirname "$(realpath "$0")")"
while IFS='|' read -r f i n p h; do
  [ $# -gt 0 ] && [[ " $* " != *" $i "* ]] && continue
  if ls "games/$f/src/"*.hx >/dev/null 2>&1; then python3 -I setup.py "$f" "$i" "$n" "$p" "$h"; echo "$i $(./build.sh "$f" "$i" 2>&1 | tail -3)"
  else echo "$i $(nice python3 -I buildmt.py "$f" "$i" "$n" "$p" "$h" | tail -3)"; fi
done < games.list
