# Flash games

Source code of the Flash games in the Shroombrew shop.

All of them were made by [Motion Twin](https://motion-twin.com/), who published their sources under the
[Creative Commons Attribution-NonCommercial-ShareAlike 4.0 license](https://creativecommons.org/licenses/by-nc-sa/4.0/):

- Hammerfest: https://github.com/motion-twin/hammerfest
- the KadoKado games: https://github.com/motion-twin/WebGamesArchives

The changed versions in this folder are shared under the same license. It covers everything in `flash/`, not the
rest of this repository. Motion Twin has nothing to do with Shroombrew and does not endorse it.

## What was changed for the Wii

- `kadokado/wii`, `kadokado/wiimt`: a small shell in place of the KadoKado website: title, controls, score, best score.
- `kadokado/english.py`: the few French words in the games, in English. Test switches turned off.
- `kadokado/quadrikolor_gfx_text.py`: the French HUD labels of Quadrikolor, which sit in `gfx.swf`, in English.
- `kadokado/games.list`: the games, their names and their controls.
- `hammerfest/wii/Wii.mt`: menu, quests, options and saved progress in place of the Hammerfest website. No account,
  no server, no two-player modes.
- Saves are read half a second after the start, because the Wii loads them in the background.

The code of each game is in `kadokado/games/<game>` and `hammerfest/class`. Pictures and sounds are unchanged and
not repeated here: take them from Motion Twin's repositories, together with their compiler, and put these files on top.

## Build

`kadokado/buildlist.sh` and `hammerfest/build.sh` make the movies (Docker, image from `kadokado/Dockerfile`).
`make.py` writes `flash.json`, the shop's list. The shop server packs each movie into a channel when somebody
downloads it (`internal/flashpkg`).
