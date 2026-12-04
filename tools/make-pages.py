"""Writes one copy of index.html per page (cards.html, status.html, ...).

GitHub Pages answers shroombrew.org/cards with cards.html, so every page needs a
file. They are all the same single page; only the title and the canonical
address differ, and site.js shows the right page from the address.
Run after editing index.html or lang/en.json:  python tools/make-pages.py
"""
import datetime
import io
import json
import os
import re

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SITE = "https://shroombrew.org"


def read(name):
    with io.open(os.path.join(ROOT, name), "r", encoding="utf-8", newline="") as f:
        return f.read()


def write(name, text):
    with io.open(os.path.join(ROOT, name), "w", encoding="utf-8", newline="") as f:
        f.write(text)


english = json.loads(read("lang/en.json"))
pages = dict(re.findall(r'^    (\w+): \{\s*title: "(\w+)"', read("site.js"), re.M))
index = read("index.html")
made = []
for name, key in sorted(pages.items()):
    if name == "index":
        continue
    title = "Shroombrew - " + english.get(key, name)
    page = index
    page = re.sub(r"<title>.*?</title>", "<title>" + title + "</title>", page, count=1)
    page = page.replace('<link rel="canonical" href="' + SITE + '/">', '<link rel="canonical" href="' + SITE + "/" + name + '">')
    page = page.replace('<meta property="og:url" content="' + SITE + '/">', '<meta property="og:url" content="' + SITE + "/" + name + '">')
    page = page.replace('<nav id="nav" data-page="index">', '<nav id="nav" data-page="' + name + '">')
    write(name + ".html", page)
    made.append(name)

today = datetime.date.today().isoformat()
urls = [("", "weekly", "1.0")] + [(n, "daily" if n == "status" else "weekly", "0.5") for n in made if n not in ("history", "friends", "link")]
write("sitemap.xml", '<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' + "".join(
    "  <url>\n    <loc>%s/%s</loc>\n    <lastmod>%s</lastmod>\n    <changefreq>%s</changefreq>\n    <priority>%s</priority>\n  </url>\n"
    % (SITE, path, today, freq, prio) for path, freq, prio in urls) + "</urlset>\n")
print("wrote", ", ".join(n + ".html" for n in made), "and sitemap.xml")
