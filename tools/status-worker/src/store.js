// Durable Object holding the status history in SQLite and running the checks.
// Same tables and rules as the old /opt/status-monitor/monitor.py, so the
// JSON the status page and Caine read keeps its exact shape.
import { DurableObject } from "cloudflare:workers";
import { GROUPS, PAGE } from "./components.js";
import { announce, showBoard } from "./discord.js";
import { NOTICES } from "./notices.js";
import { SEED } from "./seed.js";
import { runCheck, shortError, OK, DEGRADED, DOWN, PARTIAL } from "./checks.js";

const DAYS = 90;
const INTERVAL = 60;

function utcDay(seconds) {
  return new Date(seconds * 1000).toISOString().slice(0, 10);
}

function lastDays(now, count) {
  const today = new Date(now * 1000);
  const base = Date.UTC(today.getUTCFullYear(), today.getUTCMonth(), today.getUTCDate());
  const days = [];
  for (let offset = count - 1; offset >= 0; offset--) {
    days.push(new Date(base - offset * 86400000).toISOString().slice(0, 10));
  }
  return days;
}

function parseTime(value) {
  if (!value) return null;
  const ms = Date.parse(String(value));
  return Number.isNaN(ms) ? null : ms / 1000;
}

function noticeActive(notice, now) {
  const start = parseTime(notice.starts) ?? 0;
  const end = parseTime(notice.ends) ?? Infinity;
  return start <= now && now <= end;
}

function round2(value) {
  return Math.round(value * 100) / 100;
}

export class StatusStore extends DurableObject {
  constructor(ctx, env) {
    super(ctx, env);
    this.sql = ctx.storage.sql;
    this.initialized = false;
    this.running = false;
    this.cache = null;
    this.cacheAt = 0;
    // Checks are scheduled by Durable Object alarms rather than a cron
    // trigger, so the first request or alarm starts the loop by itself.
    ctx.blockConcurrencyWhile(async () => {
      this.init();
      const current = await ctx.storage.getAlarm();
      if (current === null) ctx.storage.setAlarm(Date.now() + 2000);
    });
  }

  async ensureAlarm() {
    if (!this.initialized) this.init();
    const current = await this.ctx.storage.getAlarm();
    if (current === null) this.ctx.storage.setAlarm(Date.now() + 1000);
  }

  async alarm() {
    const started = Date.now();
    try {
      await this.runChecks();
    } catch (err) {
      console.error("status check round failed: " + (err && err.stack ? err.stack : String(err)));
    }
    try {
      await this.tellDiscord();
    } catch (err) {
      console.error("Discord post failed, trying again next round: " + String(err));
    }
    try {
      let next = started + INTERVAL * 1000;
      if (next < Date.now() + 5000) next = Date.now() + 5000;
      this.ctx.storage.setAlarm(next);
    } catch (err) {
      console.error("could not schedule next status check: " + String(err));
      throw err;
    }
  }

  init() {
    this.sql.exec(`CREATE TABLE IF NOT EXISTS days(component TEXT, day TEXT, total INTEGER, ok INTEGER,
      degraded INTEGER, down INTEGER, PRIMARY KEY(component, day))`);
    this.sql.exec(`CREATE TABLE IF NOT EXISTS current(component TEXT PRIMARY KEY, state TEXT, since REAL,
      checked REAL, latency INTEGER, detail TEXT, failures INTEGER, successes INTEGER)`);
    this.sql.exec(`CREATE TABLE IF NOT EXISTS incidents(id INTEGER PRIMARY KEY AUTOINCREMENT, component TEXT,
      title TEXT, impact TEXT, status TEXT, created REAL, resolved REAL, updates TEXT)`);
    this.sql.exec("CREATE TABLE IF NOT EXISTS meta(key TEXT PRIMARY KEY, value TEXT)");
    const seeded = this.sql.exec("SELECT value FROM meta WHERE key='seed_version'").toArray()[0];
    if (!seeded) {
      // One-time import of the history the monitor on the server collected,
      // so the 90-day bars and past incidents do not start empty.
      this.ctx.storage.transactionSync(() => {
        for (const row of SEED.days) {
          this.sql.exec(
            "INSERT OR REPLACE INTO days(component,day,total,ok,degraded,down) VALUES(?,?,?,?,?,?)",
            row.component, row.day, row.total, row.ok, row.degraded, row.down
          );
        }
        for (const row of SEED.current) {
          this.sql.exec(
            "INSERT OR REPLACE INTO current(component,state,since,checked,latency,detail,failures,successes) VALUES(?,?,?,?,?,?,?,?)",
            row.component, row.state, row.since, row.checked, row.latency ?? null, row.detail ?? "",
            row.failures, row.successes
          );
        }
        for (const row of SEED.incidents) {
          this.sql.exec(
            "INSERT OR REPLACE INTO incidents(id,component,title,impact,status,created,resolved,updates) VALUES(?,?,?,?,?,?,?,?)",
            row.id, row.component, row.title, row.impact, row.status, row.created, row.resolved ?? null, row.updates
          );
        }
        this.sql.exec("INSERT INTO meta(key,value) VALUES('seed_version', ?)", String(SEED.version));
      });
    }
    // Old incidents were written as "we"; one person runs Shroombrew.
    this.sql.exec("UPDATE incidents SET updates=replace(updates,'We are ','M is ') WHERE updates LIKE '%We are %'");
    this.initialized = true;
  }

  async runChecks() {
    if (!this.initialized) this.init();
    if (this.running) return { skipped: true };
    this.running = true;
    try {
      const components = [];
      for (const group of GROUPS) for (const component of group.components) components.push(component);
      const results = {};
      let next = 0;
      async function worker(self) {
        while (next < components.length) {
          const component = components[next++];
          try {
            results[component.id] = await runCheck(component.check);
          } catch (err) {
            results[component.id] = [DOWN, null, shortError(err)];
          }
        }
      }
      // Two components at a time, to stay below the limit of six connections.
      await Promise.all([worker(this), worker(this)]);
      this.ctx.storage.transactionSync(() => {
        for (const component of components) {
          const [state, latency, detail] = results[component.id];
          this.record(component, state, latency, detail);
        }
      });
      this.cache = null;
      this.cacheAt = 0;
      return { ok: true };
    } finally {
      this.running = false;
    }
  }

  async tellDiscord() {
    const now = Date.now() / 1000;
    const get = (key) => this.sql.exec("SELECT value FROM meta WHERE key=?", key).toArray()[0]?.value;
    const set = (key, value) => this.sql.exec("INSERT OR REPLACE INTO meta(key,value) VALUES(?,?)", key, value);
    const states = {};
    for (const r of this.sql.exec("SELECT component, state FROM current").toArray()) states[r.component] = r.state;
    const before = JSON.parse(get("discord") ?? "{}");
    const after = await announce(this.env, before, states, now);
    if (after !== before) set("discord", JSON.stringify(after));
    const shown = get("discord_board");
    const shows = await showBoard(this.env, shown, JSON.parse(this.getStatus()), now);
    if (shows !== shown) set("discord_board", shows);
  }

  record(component, state, latency, detail) {
    const now = Date.now() / 1000;
    const cid = component.id;
    const day = utcDay(now);
    this.sql.exec(
      `INSERT INTO days(component,day,total,ok,degraded,down) VALUES(?,?,1,?,?,?)
       ON CONFLICT(component,day) DO UPDATE SET total=total+1, ok=ok+excluded.ok,
       degraded=degraded+excluded.degraded, down=down+excluded.down`,
      cid, day, state === OK ? 1 : 0, state === DEGRADED || state === PARTIAL ? 1 : 0, state === DOWN ? 1 : 0
    );
    const row = this.sql.exec("SELECT state, since, failures, successes FROM current WHERE component=?", cid).toArray()[0];
    let shown, since, failures, successes;
    if (row) {
      shown = row.state;
      since = row.since;
      failures = row.failures;
      successes = row.successes;
    } else {
      shown = OK;
      since = now;
      failures = 0;
      successes = 0;
    }
    failures = state !== OK ? failures + 1 : 0;
    successes = state === OK ? successes + 1 : 0;
    // One failed check is a blip; the published state changes after two in a row.
    const newShown = (state === OK && (successes >= 2 || shown === OK)) || failures >= 2 ? state : shown;
    if (newShown !== shown) {
      since = now;
      this.transition(component, shown, newShown, detail, now);
    }
    this.sql.exec(
      "INSERT OR REPLACE INTO current(component,state,since,checked,latency,detail,failures,successes) VALUES(?,?,?,?,?,?,?,?)",
      cid, newShown, since, now, latency ?? null, detail ?? "", failures, successes
    );
  }

  transition(component, oldState, newState, detail, now) {
    const name = component.name;
    const open = this.sql.exec(
      "SELECT id, updates FROM incidents WHERE component=? AND resolved IS NULL ORDER BY id DESC LIMIT 1",
      component.id
    ).toArray()[0];
    if (newState === OK) {
      if (open) {
        const updates = JSON.parse(open.updates);
        updates.push({ status: "resolved", at: now, body: `${name} is working normally again.` });
        this.sql.exec(
          "UPDATE incidents SET status='resolved', resolved=?, updates=? WHERE id=?",
          now, JSON.stringify(updates), open.id
        );
      }
      return;
    }
    const impact = newState === DOWN ? "major" : "minor";
    const wording = newState === DOWN ? "is not responding" : newState === PARTIAL ? "is partly unavailable" : "is running slowly";
    const body =
      `Automatic monitoring noticed that ${name} ${wording}` +
      (detail ? ` (${detail}).` : ".") +
      " M is looking into it.";
    if (open) {
      const updates = JSON.parse(open.updates);
      updates.push({ status: "investigating", at: now, body });
      this.sql.exec("UPDATE incidents SET impact=?, updates=? WHERE id=?", impact, JSON.stringify(updates), open.id);
    } else {
      const title =
        newState === DOWN ? `${name} outage` : newState === PARTIAL ? `${name} partly unavailable` : `${name} slow`;
      this.sql.exec(
        "INSERT INTO incidents(component,title,impact,status,created,updates) VALUES(?,?,?,?,?,?)",
        component.id, title, impact, "investigating", now,
        JSON.stringify([{ status: "investigating", at: now, body }])
      );
    }
  }

  getStatus() {
    if (!this.initialized) this.init();
    const now = Date.now() / 1000;
    if (this.cache && now - this.cacheAt < 15) return this.cache;
    this.cache = JSON.stringify(this.build(now));
    this.cacheAt = now;
    return this.cache;
  }

  build(now) {
    const span = lastDays(now, DAYS);
    const notices = Array.isArray(NOTICES) ? NOTICES : [];
    const maintenance = new Set();
    for (const notice of notices) {
      if (notice.type === "maintenance" && noticeActive(notice, now)) {
        for (const cid of notice.components || []) maintenance.add(cid);
      }
    }
    const rank = { operational: 0, degraded_performance: 1, partial_outage: 2, major_outage: 3, under_maintenance: 0 };
    const groups = [];
    let worst = 0;
    for (const group of GROUPS) {
      const items = [];
      for (const component of group.components) {
        const cid = component.id;
        const row = this.sql.exec(
          "SELECT state, since, checked, latency, detail FROM current WHERE component=?",
          cid
        ).toArray()[0];
        const state0 = row ? row.state : OK;
        const since = row ? row.since : null;
        const checked = row ? row.checked : null;
        const latency = row ? row.latency : null;
        const detail = row ? row.detail : "";
        const state = maintenance.has(cid) ? "under_maintenance" : state0;
        worst = Math.max(worst, rank[state] ?? 0);
        const history = new Map();
        for (const r of this.sql.exec(
          "SELECT day, total, ok, degraded, down FROM days WHERE component=? AND day>=?",
          cid, span[0]
        ).toArray()) {
          history.set(r.day, r);
        }
        const days = [];
        let totalAll = 0;
        let weightedDown = 0;
        for (const day of span) {
          const h = history.get(day);
          if (!h) {
            days.push({ date: day, status: "nodata" });
            continue;
          }
          const lost = h.down + 0.3 * h.degraded;
          totalAll += h.total;
          weightedDown += lost;
          const uptime = h.total ? round2(100 * (1 - lost / h.total)) : null;
          const status = h.down && h.down / h.total > 0.05 ? "outage" : h.down || h.degraded ? "degraded" : "ok";
          days.push({ date: day, status, uptime });
        }
        items.push({
          id: cid,
          name: component.name,
          description: component.description || "",
          status: state,
          since,
          checked,
          latency_ms: latency,
          detail: state !== OK ? detail : "",
          uptime_90d: totalAll ? round2(100 * (1 - weightedDown / totalAll)) : null,
          days,
        });
      }
      groups.push({ name: group.name, description: group.description || "", components: items });
    }
    const overall = [
      "All Systems Operational",
      "Minor Service Disruption",
      "Partial System Outage",
      "Major System Outage",
    ][worst];
    const cutoff = now - 15 * 86400;
    // "wfc-" rows belong to another project that was once shown here.
    const incidents = this.sql.exec(
      "SELECT id, component, title, impact, status, created, resolved, updates FROM incidents WHERE component NOT LIKE 'wfc-%' AND (created>=? OR resolved IS NULL) ORDER BY created DESC LIMIT 50",
      cutoff
    ).toArray().map((row) => ({
      id: row.id,
      component: row.component,
      name: row.title,
      impact: row.impact,
      status: row.status,
      created: row.created,
      resolved: row.resolved,
      updates: JSON.parse(row.updates).reverse(),
    }));
    const shownNotices = notices.filter((notice) => noticeActive(notice, now) || notice.type !== "maintenance").slice(0, 20);
    return {
      page: { name: PAGE.name, url: PAGE.url, updated: now, interval: INTERVAL },
      status: { indicator: ["none", "minor", "major", "critical"][worst], description: overall },
      groups,
      incidents,
      notices: shownNotices,
    };
  }
}
