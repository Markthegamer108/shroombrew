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
//  - Wii DNS: was one UDP query; Workers have no UDP, so it asks over TCP.
//  - wwfc.duckdns.org: was asked at 1.1.1.1 over UDP; now Cloudflare's
//    DNS-over-HTTPS (the same resolver).
//  - Login: was HTTP to the bare IP; Workers' fetch() refuses bare IPs, so it
//    sends the same request over a raw TCP socket.

export const PAGE = { name: "Shroombrew Status", url: "https://shroombrew.org/status" };

const WFC = "92.5.103.45";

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
  {
    name: "WiiWave",
    description: "Online play for Mario Kart Wii and other Nintendo WFC games.",
    components: [
      {
        id: "wfc-dns", name: "Wii DNS", description: "The DNS server Wiis are pointed at.",
        check: { type: "dns_tcp", server: WFC, name: "nas.wwfc.duckdns.org", expect: WFC },
      },
      {
        id: "wfc-address", name: "wwfc.duckdns.org", description: "The public name patched games look up.",
        check: { type: "doh", name: "wwfc.duckdns.org", expect: WFC },
      },
      {
        id: "wfc-login", name: "Login", description: "Nintendo WFC account and profile server.",
        check: { type: "raw_http", host: WFC, port: 80, path: "/ac", host_header: "naswii.nintendowifi.net" },
      },
      {
        id: "wfc-match", name: "Matchmaking", description: "GameSpy-style lobby and race servers.",
        check: { type: "tcp", host: WFC, ports: [29900, 29901, 28910, 29920] },
      },
    ],
  },
];

// Pages allowed to read status.json from a browser (same list as nginx had).
export const CORS_ORIGINS = ["https://shroombrew.org", "https://www.shroombrew.org", "https://markthegamer108.github.io"];
