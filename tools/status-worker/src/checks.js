// The checks the old status-monitor ran on the server, rewritten to run in a
// Cloudflare Worker. Each returns [state, latency_ms, detail].
import { connect } from "cloudflare:sockets";

export const OK = "operational";
export const DEGRADED = "degraded_performance";
export const DOWN = "major_outage";
export const PARTIAL = "partial_outage";

export const USER_AGENT = "ShroombrewStatus/1.0 (+https://shroombrew.org/status)";

const RANK = { operational: 0, degraded_performance: 1, partial_outage: 2, major_outage: 3 };

function timeoutError() {
  const err = new Error("timed out");
  err.name = "TimeoutError";
  return err;
}

export function shortError(err) {
  const name = err && err.name ? err.name : "Error";
  const message = err && err.message ? err.message : String(err);
  if (name === "AbortError" || name === "TimeoutError") return "TimeoutError: timed out";
  return (name + ": " + message).slice(0, 120);
}

function withTimeout(promise, ms) {
  let timer;
  const timeout = new Promise((_, reject) => {
    timer = setTimeout(() => reject(timeoutError()), ms);
  });
  return Promise.race([Promise.resolve(promise), timeout]).finally(() => clearTimeout(timer));
}

async function closeQuietly(socket) {
  try {
    await socket.close();
  } catch (_) {}
}

async function openSocket(host, port, ms) {
  const socket = connect({ hostname: host, port });
  try {
    await withTimeout(socket.opened, ms);
  } catch (err) {
    await closeQuietly(socket);
    throw err;
  }
  return socket;
}

// -- http ---------------------------------------------------------------------------------
async function checkHttp(spec) {
  const timeoutMs = (spec.timeout ?? 8) * 1000;
  const headers = { "user-agent": USER_AGENT, ...(spec.headers || {}) };
  const expectStatus = spec.expect_status || [200];
  const controller = new AbortController();
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    controller.abort();
  }, timeoutMs);
  const started = performance.now();
  try {
    let response;
    try {
      response = await fetch(spec.url, { headers, redirect: "follow", signal: controller.signal });
    } catch (err) {
      return [DOWN, null, timedOut ? "TimeoutError: timed out" : shortError(err)];
    }
    const code = response.status;
    if (!expectStatus.includes(code)) {
      try {
        await response.body?.cancel();
      } catch (_) {}
      return [DOWN, Math.round(performance.now() - started), "HTTP " + code];
    }
    if (spec.expect_body !== undefined || spec.json_field !== undefined) {
      let text;
      try {
        text = await response.text();
      } catch (err) {
        return [DOWN, null, timedOut ? "TimeoutError: timed out" : shortError(err)];
      }
      if (spec.expect_body !== undefined && !text.includes(spec.expect_body)) {
        return [DOWN, Math.round(performance.now() - started), "unexpected response"];
      }
      if (spec.json_field !== undefined) {
        let value;
        try {
          value = JSON.parse(text);
          for (const key of spec.json_field.split(".")) value = value[key];
        } catch (_) {
          return [DOWN, Math.round(performance.now() - started), "unreadable health data"];
        }
        const mapped = (spec.json_map || {})[String(value)];
        if (mapped) return [mapped, Math.round(performance.now() - started), String(value)];
      }
    } else {
      try {
        await response.body?.cancel();
      } catch (_) {}
    }
    const latency = Math.round(performance.now() - started);
    if (latency > (spec.slow_ms ?? 4000)) return [DEGRADED, latency, `slow (${latency} ms)`];
    return [OK, latency, ""];
  } finally {
    clearTimeout(timer);
  }
}

// -- tcp ----------------------------------------------------------------------------------
async function checkTcp(spec) {
  const timeoutMs = (spec.timeout ?? 5) * 1000;
  const started = performance.now();
  const failed = [];
  let firstError = null;
  const each = spec.ports.map(async (port) => {
    try {
      const socket = await openSocket(spec.host, port, timeoutMs);
      await closeQuietly(socket);
    } catch (err) {
      failed.push(port);
      if (!firstError) firstError = err;
    }
  });
  await Promise.all(each);
  const latency = Math.round((performance.now() - started) / Math.max(1, spec.ports.length));
  if (!failed.length) return [OK, latency, ""];
  if (failed.length === spec.ports.length) return [DOWN, null, "no port answers"];
  return [PARTIAL, latency, "port " + failed.join(", ") + " closed"];
}

// -- all of the listed checks must pass ---------------------------------------------------
async function checkAll(spec) {
  const results = await Promise.all(spec.checks.map((sub) => runCheck(sub)));
  let worst = OK;
  let latency = null;
  const details = [];
  for (const [state, ms, detail] of results) {
    if ((RANK[state] ?? 0) > (RANK[worst] ?? 0)) worst = state;
    if (ms != null) latency = latency == null ? ms : Math.max(latency, ms);
    if (detail) details.push(detail);
  }
  return [worst, latency, details.join("; ")];
}

const CHECKS = {
  http: checkHttp,
  tcp: checkTcp,
  all: checkAll,
};

export async function runCheck(spec) {
  const check = CHECKS[spec.type];
  if (!check) return [DOWN, null, "unknown check type"];
  return check(spec);
}
