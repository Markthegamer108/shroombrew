// Shroombrew status monitor on Cloudflare.
// A Durable Object alarm checks the services every minute from outside the
// server; the result is served at https://shop.shroombrew.org/status.json.
// When the server is down, the Worker is still up and shows the outage.
import { CORS_ORIGINS } from "./components.js";

export { StatusStore } from "./store.js";

function store(env) {
  return env.STATUS.get(env.STATUS.idFromName("status"));
}

function corsOrigin(request) {
  const origin = request.headers.get("Origin");
  return origin && CORS_ORIGINS.includes(origin) ? origin : "";
}

export default {
  // Kept as a fallback kick if the account's cron trigger ever starts firing;
  // the regular schedule is the Durable Object alarm (see store.js).
  async scheduled(controller, env, ctx) {
    await store(env).ensureAlarm();
  },

  async fetch(request, env, ctx) {
    const url = new URL(request.url);
    const plain = { "content-type": "text/plain; charset=utf-8" };
    if (url.pathname !== "/status.json") {
      return new Response("Not found\n", { status: 404, headers: plain });
    }
    const origin = corsOrigin(request);
    const headers = {
      "content-type": "application/json",
      "cache-control": "public, max-age=30",
      "vary": "Origin",
    };
    if (origin) headers["access-control-allow-origin"] = origin;
    if (request.method === "OPTIONS") {
      headers["access-control-allow-methods"] = "GET, HEAD, OPTIONS";
      headers["access-control-allow-headers"] = "Content-Type";
      return new Response(null, { status: 204, headers });
    }
    if (request.method !== "GET" && request.method !== "HEAD") {
      return new Response("Method not allowed\n", {
        status: 405,
        headers: { ...plain, Allow: "GET, HEAD, OPTIONS" },
      });
    }
    const body = await store(env).getStatus();
    headers["content-length"] = String(new TextEncoder().encode(body).byteLength);
    return new Response(request.method === "HEAD" ? null : body, { status: 200, headers });
  },
};
