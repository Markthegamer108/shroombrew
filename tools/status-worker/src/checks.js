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

// -- dns over tcp -------------------------------------------------------------------------
function encodeDnsName(name) {
  const labels = name.replace(/\.$/, "").split(".");
  const parts = [];
  for (const label of labels) {
    const bytes = new TextEncoder().encode(label);
    parts.push(bytes.length, ...bytes);
  }
  parts.push(0);
  return parts;
}

function buildDnsQuery(id, name) {
  const labels = encodeDnsName(name);
  const message = new Uint8Array(12 + labels.length + 4);
  const view = new DataView(message.buffer);
  view.setUint16(0, id);
  view.setUint16(2, 0x0100); // RD
  view.setUint16(4, 1); // QDCOUNT
  message.set(labels, 12);
  view.setUint16(12 + labels.length, 1); // QTYPE A
  view.setUint16(12 + labels.length + 2, 1); // QCLASS IN
  const out = new Uint8Array(2 + message.length);
  new DataView(out.buffer).setUint16(0, message.length);
  out.set(message, 2);
  return out;
}

function skipDnsName(message, offset) {
  for (let hops = 0; hops < 128; hops++) {
    if (offset >= message.length) return -1;
    const length = message[offset];
    if (length === 0) return offset + 1;
    if ((length & 0xc0) === 0xc0) return offset + 2;
    if (length & 0xc0) return -1;
    offset += 1 + length;
  }
  return -1;
}

function parseDnsAnswers(message, expectId) {
  if (message.length < 12) return { error: "bad DNS reply" };
  const view = new DataView(message.buffer, message.byteOffset, message.byteLength);
  if (view.getUint16(0) !== expectId) return { error: "bad DNS reply" };
  const flags = view.getUint16(2);
  const questions = view.getUint16(4);
  const answers = view.getUint16(6);
  if ((flags & 0x000f) !== 0 || answers === 0) return { error: "no answer" };
  let offset = 12;
  for (let i = 0; i < questions; i++) {
    offset = skipDnsName(message, offset);
    if (offset < 0 || offset + 4 > message.length) return { error: "bad DNS reply" };
    offset += 4;
  }
  const addresses = [];
  for (let i = 0; i < answers; i++) {
    offset = skipDnsName(message, offset);
    if (offset < 0 || offset + 10 > message.length) break;
    const type = view.getUint16(offset);
    const rdlength = view.getUint16(offset + 8);
    offset += 10;
    if (offset + rdlength > message.length) break;
    if (type === 1 && rdlength === 4) {
      addresses.push(`${message[offset]}.${message[offset + 1]}.${message[offset + 2]}.${message[offset + 3]}`);
    }
    offset += rdlength;
  }
  return { addresses };
}

async function readDnsReply(reader) {
  let buffer = new Uint8Array(0);
  for (;;) {
    const { value, done } = await reader.read();
    if (value) {
      const next = new Uint8Array(buffer.length + value.length);
      next.set(buffer, 0);
      next.set(value, buffer.length);
      buffer = next;
    }
    if (buffer.length >= 2) {
      const needed = 2 + ((buffer[0] << 8) | buffer[1]);
      if (buffer.length >= needed) return buffer.subarray(2, needed);
    }
    if (buffer.length > 4096) throw new Error("DNS reply too large");
    if (done) throw new Error("connection closed");
  }
}

async function checkDnsTcp(spec) {
  const timeoutMs = (spec.timeout ?? 4) * 1000;
  const started = performance.now();
  const id = Math.floor(Math.random() * 65536);
  let socket;
  try {
    socket = await openSocket(spec.server, 53, timeoutMs);
    const writer = socket.writable.getWriter();
    const reader = socket.readable.getReader();
    try {
      await withTimeout(writer.write(buildDnsQuery(id, spec.name)), timeoutMs);
      const reply = await withTimeout(readDnsReply(reader), timeoutMs);
      const latency = Math.round(performance.now() - started);
      const parsed = parseDnsAnswers(reply, id);
      if (parsed.error) return [DOWN, latency, parsed.error];
      if (spec.expect && !parsed.addresses.includes(spec.expect)) {
        return [DEGRADED, latency, "answers with a different address"];
      }
      return [OK, latency, ""];
    } finally {
      try {
        reader.releaseLock();
      } catch (_) {}
      try {
        writer.releaseLock();
      } catch (_) {}
    }
  } catch (err) {
    return [DOWN, null, shortError(err)];
  } finally {
    if (socket) await closeQuietly(socket);
  }
}

// -- dns over https -----------------------------------------------------------------------
async function checkDoh(spec) {
  const url = "https://cloudflare-dns.com/dns-query?name=" + encodeURIComponent(spec.name) + "&type=A";
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), (spec.timeout ?? 4) * 1000);
  const started = performance.now();
  try {
    let response;
    try {
      response = await fetch(url, {
        headers: { accept: "application/dns-json", "user-agent": USER_AGENT },
        signal: controller.signal,
      });
    } catch (err) {
      return [DOWN, null, shortError(err)];
    }
    if (response.status !== 200) {
      try {
        await response.body?.cancel();
      } catch (_) {}
      return [DOWN, Math.round(performance.now() - started), "HTTP " + response.status];
    }
    let payload;
    try {
      payload = await response.json();
    } catch (err) {
      return [DOWN, Math.round(performance.now() - started), "bad DNS reply"];
    }
    const latency = Math.round(performance.now() - started);
    const answers = Array.isArray(payload && payload.Answer) ? payload.Answer : [];
    const addresses = answers.filter((a) => a && a.type === 1 && typeof a.data === "string").map((a) => a.data);
    if (!addresses.length) return [DOWN, latency, "no answer"];
    if (spec.expect && !addresses.includes(spec.expect)) {
      return [DEGRADED, latency, "answers with a different address"];
    }
    return [OK, latency, ""];
  } finally {
    clearTimeout(timer);
  }
}

// -- plain HTTP over a raw socket (Workers fetch() refuses bare IP addresses) --------------
async function readStatusLine(reader) {
  let text = "";
  const decoder = new TextDecoder();
  for (;;) {
    const { value, done } = await reader.read();
    if (value) text += decoder.decode(value, { stream: true });
    const end = text.indexOf("\n");
    if (end >= 0) return text.slice(0, end);
    if (text.length > 4096) throw new Error("response too long");
    if (done) {
      if (text.length) return text;
      throw new Error("connection closed");
    }
  }
}

async function checkRawHttp(spec) {
  const timeoutMs = (spec.timeout ?? 8) * 1000;
  const started = performance.now();
  let socket;
  try {
    socket = await openSocket(spec.host, spec.port || 80, timeoutMs);
    const writer = socket.writable.getWriter();
    const reader = socket.readable.getReader();
    try {
      const request =
        `GET ${spec.path || "/"} HTTP/1.1\r\n` +
        `Host: ${spec.host_header}\r\n` +
        `User-Agent: ${USER_AGENT}\r\n` +
        `Connection: close\r\n\r\n`;
      await withTimeout(writer.write(new TextEncoder().encode(request)), timeoutMs);
      const line = await withTimeout(readStatusLine(reader), timeoutMs);
      const latency = Math.round(performance.now() - started);
      const match = /^HTTP\/\d(?:\.\d)?\s+(\d{3})\b/.exec(line.trim());
      if (!match) return [DOWN, latency, "unexpected response"];
      const code = parseInt(match[1], 10);
      if (code !== 200) return [DOWN, latency, "HTTP " + code];
      return [OK, latency, ""];
    } finally {
      try {
        reader.releaseLock();
      } catch (_) {}
      try {
        writer.releaseLock();
      } catch (_) {}
    }
  } catch (err) {
    return [DOWN, null, shortError(err)];
  } finally {
    if (socket) await closeQuietly(socket);
  }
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
  dns_tcp: checkDnsTcp,
  doh: checkDoh,
  raw_http: checkRawHttp,
};

export async function runCheck(spec) {
  const check = CHECKS[spec.type];
  if (!check) return [DOWN, null, "unknown check type"];
  return check(spec);
}
