# Wii patch for BFDIA 5b

The game reads `levels.txt` with `LoadVars.load("levels.txt")` from its own folder.
The Wii Flash player does not load local files that way, so the game stays blank.
`patch_bfdia5b.py` embeds `levels.txt` in frame 3's script (the DoAction tag that
contains "levels.txt"): the URL is changed to `no_data.tx` and the script sets
`lv.loadedLevels` and calls `lv.onLoad(true)` with the level text, LF changed to
CRLF the way LoadVars delivers it. Tested in Dolphin on Wii: menu, dialogue and
level 1 play. License GPL-3.0 (carykh/5b); publishing needs the operator's yes.
