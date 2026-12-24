#!/usr/bin/env python3
"""Refresh the homebrew in catalog.json from Open Shop Channel.

    python3 -I homebrew_merge.py CATALOG OSC_CONTENTS OUT [PINS]

OSC_CONTENTS is https://hbb1.oscwii.org/api/v3/contents. Homebrew entries
(those downloaded from hbb1.oscwii.org/api/contents/) are replaced by Open Shop
Channel's current records, new apps are added, and apps it no longer lists
are kept (the shop's release check hides them if their file is gone).
PINS (from `shroombrew catalog-check CATALOG --pins PINS`) holds the SD-safe
title ID each homebrew app was given; it is recorded as "sd_title_id" so no
app's ID changes when others join. New apps get "added" (today), which shows
the shop's NEW badge for 30 days.
Everything else (WiiWare, Virtual Console, DLC, channels) is left exactly as
it is. Nothing is written if the Open Shop Channel list looks wrong.
Exit codes: 0 written, 3 nothing changed, 1 refused.
"""
import json
import re
import sys
import time

ZIP_PREFIX = "https://hbb1.oscwii.org/api/contents/"
SLUG = re.compile(r"^[A-Za-z0-9_-]{1,64}$")
TITLE_ID = re.compile(r"^[0-9A-Fa-f]{16}$")


def is_homebrew(app):
    return isinstance(app.get("url"), dict) and str(app["url"].get("zip", "")).startswith(ZIP_PREFIX)


def check(app):
    """Why an Open Shop Channel record can't be used, or None."""
    if not isinstance(app, dict):
        return "not an object"
    slug = app.get("slug")
    if not isinstance(slug, str) or not SLUG.match(slug):
        return "bad slug"
    if not isinstance(app.get("name"), str) or not app["name"].strip():
        return "no name"
    url = app.get("url")
    if not isinstance(url, dict) or url.get("zip") != f"{ZIP_PREFIX}{slug}/{slug}.zip":
        return "unexpected download address"
    icon = url.get("icon")
    if icon is not None and icon != f"{ZIP_PREFIX}{slug}/icon.png":
        return "unexpected icon address"
    shop = app.get("shop")
    if not isinstance(shop, dict) or not TITLE_ID.match(str(shop.get("title_id", ""))):
        return "bad title ID"
    if not isinstance(shop.get("title_version"), int) or not 0 <= shop["title_version"] < 65536:
        return "bad title version"
    return None


def main(catalog_path, osc_path, out_path, pins_path=None):
    with open(catalog_path, encoding="utf-8") as f:
        catalog = json.load(f)
    with open(osc_path, encoding="utf-8") as f:
        osc = json.load(f)
    if not isinstance(catalog, list) or not isinstance(osc, list):
        print("refused: not a list", file=sys.stderr)
        return 1
    ours = [a for a in catalog if is_homebrew(a)]
    others = [a for a in catalog if not is_homebrew(a)]
    taken = {a.get("slug") for a in others}
    fresh, skipped = [], []
    for app in osc:
        why = check(app)
        if why is None and app["slug"] in taken:
            why = "slug used by a non-homebrew title"
        if why:
            skipped.append(f"{app.get('slug') if isinstance(app, dict) else '?'}: {why}")
            continue
        taken.add(app["slug"])
        fresh.append(app)
    # A broken or partial answer must not shrink the shop.
    if len(fresh) < max(200, int(len(ours) * 0.9)):
        print(f"refused: only {len(fresh)} usable apps from Open Shop Channel (the shop has {len(ours)})", file=sys.stderr)
        return 1
    pins = {}
    if pins_path:
        with open(pins_path, encoding="utf-8") as f:
            pins = json.load(f)
    have = {a["slug"]: a for a in ours}
    now = int(time.time())
    for app in fresh:
        old = have.get(app["slug"])
        if old is None:
            app["added"] = now
        elif "added" in old:
            app["added"] = old["added"]
        pin = pins.get(app["slug"]) or (old or {}).get("sd_title_id")
        if isinstance(pin, str) and TITLE_ID.match(pin):
            app["sd_title_id"] = pin.upper()
    listed = {a["slug"] for a in fresh}
    gone = [a for a in ours if a["slug"] not in listed]
    for app in gone:
        if app["slug"] in pins:
            app["sd_title_id"] = pins[app["slug"]].upper()
    added = sorted(s for s in listed if s not in have)
    bare = lambda a: {k: v for k, v in a.items() if k != "sd_title_id"}
    changed = sorted(a["slug"] for a in fresh if a["slug"] in have and bare(a) != bare(have[a["slug"]]))
    # Homebrew comes first in the catalogue, as it always has.
    result = fresh + gone + others
    if result == catalog:
        print("no change")
        return 3
    text = json.dumps(result, indent=1, ensure_ascii=False).replace("\n", "\r\n")
    with open(out_path, "w", encoding="utf-8", newline="") as f:
        f.write(text)
    print(f"{len(added)} new: {', '.join(added) or '-'}")
    print(f"{len(changed)} updated: {', '.join(changed) or '-'}")
    print(f"{len(gone)} no longer on Open Shop Channel (kept): {', '.join(a['slug'] for a in gone) or '-'}")
    for s in skipped:
        print(f"skipped {s}")
    return 0


if __name__ == "__main__":
    if len(sys.argv) not in (4, 5):
        print(__doc__, file=sys.stderr)
        sys.exit(1)
    sys.exit(main(*sys.argv[1:]))
