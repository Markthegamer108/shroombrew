# Shroombrew community site

The website for [Shroombrew](https://shop.shroombrew.org/), a free Wii Shop Channel style
downloader for homebrew. Get Wii Points cards, link your Wii, send gifts and
browse the catalog.

Shroombrew is free, and so are its Wii Points. If someone charged you for it,
ask for your money back.

The live services (cards, linking, gifts) run on the Shroombrew server, which
also reads the translations in `lang/` for the pages it shows on the Wii.

## Posting an update

Updates go in `news.json`, newest first. The start page shows them in the
Important Info box; anything less than a week old gets the NEW badge.

    {"date": "2026-12-24", "title": "Merry Christmas",
     "body": "The shop has a new song all December.", "link": "/titles"}

`link` is optional. `title` and `body` can also be per language:
`{"en": "...", "de": "..."}`.

## Pages

Each page has an address of its own (/cards, /status, ...). GitHub Pages needs
a file for each, so after editing `index.html` or `lang/en.json` run

    python tools/make-en-inline.py
    python tools/make-pages.py

Not affiliated with Nintendo.

