# Shroombrew status monitor

Runs the uptime checks for the Shroombrew status page on Cloudflare instead of
on the shop server. If the server goes down, the Worker is still up and the
status page shows the outage.

- Served at `https://shop.shroombrew.org/status.json` by a Worker route on the
  `shroombrew.org` zone. The route answers at Cloudflare's edge and never calls
  the origin, so it keeps working while the server is offline.
- The same JSON shape, components, history, incident rules and CORS headers as
  the old server-side monitor, so `https://shroombrew.org/status` and the
  Caine/Alphonse `/status` command need no changes.
- State is kept in a SQLite-backed Durable Object (`StatusStore`). An alarm
  inside the Durable Object runs the checks every minute; the cron trigger in
  `wrangler.jsonc` is only a fallback that makes sure the alarm is armed.
- Two failed checks in a row open an incident; two good checks resolve it. A
  single failure is ignored, as before.
- `src/seed.js` holds the history and incidents exported from the old monitor
  on 24 December 2026. It is imported once, when the Durable Object is created.

## Checks

| Component | What it checks |
| --- | --- |
| `wii-shop` | TCP 443 on `ecs.wiirw.bot.nu` and HTTPS `https://shop.shroombrew.org/healthz` |
| `shop-web` | HTTPS `https://shop.shroombrew.org/` |
| `website` | HTTPS `https://shroombrew.org/` |
| `catalog-db` | HTTPS `https://shop.shroombrew.org/healthz/db` (database round trip) |
| `wfc-dns` | DNS over TCP to `92.5.103.45:53` (`nas.wwfc.duckdns.org` → `92.5.103.45`) |
| `wfc-address` | DNS over HTTPS, Cloudflare resolver (`wwfc.duckdns.org` → `92.5.103.45`) |
| `wfc-login` | Raw HTTP to `92.5.103.45:80`, `Host: naswii.nintendowifi.net`, path `/ac` |
| `wfc-match` | TCP to the matchmaking ports |

Two components are checked at a time so the Worker stays under the limit of six
simultaneous outgoing connections.

## Discord

When a part of the shop goes down or comes back, `src/discord.js` posts in
#status and pings the "Shop status" role. The first message there is a board with
the state of every service; it is edited whenever one changes. It needs the bot's token, stored once
as a secret with `npx wrangler secret put DISCORD_TOKEN`; without it nothing is
posted.

## Local development

```sh
npm install
npx wrangler dev --port 8787 --ip 127.0.0.1
curl -s http://127.0.0.1:8787/status.json
```

An alarm fires a couple of seconds after the first request. To trigger a round
immediately during local testing with `--test-scheduled`:

```sh
curl 'http://127.0.0.1:8787/cdn-cgi/local/scheduled?cron=*+*+*+*+*'
```

## Deploy

Requires a Cloudflare login (`npx wrangler login`) or `CLOUDFLARE_API_TOKEN`
with Workers Scripts and Workers Routes edit access for the account that owns
`shroombrew.org`.

```sh
npx wrangler deploy
```

Then check that the edge serves the file with fresh `checked` timestamps:

```sh
curl -s https://shop.shroombrew.org/status.json | head -c 400
```

Manual notices (maintenance windows and announcements) are edited in
`src/notices.js`. Components and their descriptions are in
`src/components.js`; check implementations are in `src/checks.js`.
