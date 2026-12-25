// What the status page shows and how each part is checked. Same ids, names
// and groups as the server's old /etc/status-monitor/components.json, so the
// history carries over and shroombrew.org/status and Alphonse need no change.
//
// The checks run on Cloudflare, outside the server, so the page still works
// (and shows the outage) when the server is down. Differences from the old
// checks, because a Worker cannot do everything a program on the server can:
//  - wii-shop: the console address uses a certificate from the Open Shop
//    Channel CA, which only a Wii trusts. So this checks that the console
//    address answers on port 443 and that the shop program is healthy.
//  - catalog-db: was "is postgresql running" on the server; now the shop's
//    /healthz/db, which answers ok only when the database responds.

export const PAGE = { name: "Shroombrew Status", url: "https://shroombrew.org/status" };

export const GROUPS = [
  {
    name: "Wii Shop Channel",
    description: "Shroombrew's revival of the Wii Shop Channel.",
    components: [
      {
        id: "wii-shop", name: "Shop on the Wii",
        description: "What the Wii Shop Channel on a console connects to.",
        check: { type: "all", checks: [
          { type: "tcp", host: "ecs.wiirw.bot.nu", ports: [443] },
          { type: "http", url: "https://shop.shroombrew.org/healthz", expect_body: "ok" },
        ] },
      },
      {
        id: "shop-web", name: "shop.shroombrew.org", description: "The shop in your web browser.",
        check: { type: "http", url: "https://shop.shroombrew.org/", slow_ms: 5000 },
      },
      {
        id: "website", name: "shroombrew.org", description: "This website.",
        check: { type: "http", url: "https://shroombrew.org/", slow_ms: 5000 },
      },
      {
        id: "catalog-db", name: "Catalog database", description: "Titles, prices and downloads.",
        check: { type: "http", url: "https://shop.shroombrew.org/healthz/db", expect_body: "ok" },
      },
    ],
  },
];

// Pages allowed to read status.json from a browser (same list as nginx had).
export const CORS_ORIGINS = ["https://shroombrew.org", "https://www.shroombrew.org", "https://markthegamer108.github.io"];
