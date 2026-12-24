// Posts to #status on Shroombrew's Discord server when a part of the shop goes
// down or comes back. This runs here and not in the bot, because the bot is on
// the shop's server and would be gone together with it.
//
// It compares what is down now with what was announced last, so a post Discord
// did not accept is simply tried again a minute later. Slowness is not posted.
// Without the secret DISCORD_TOKEN nothing is sent.
import { GROUPS } from "./components.js";
import { DOWN, PARTIAL } from "./checks.js";

const API = "https://discord.com/api/v10";
const COMPONENTS = GROUPS[0].components; // the shop, not WiiWave

export function changes(announced, states) {
  const down = COMPONENTS.map((c) => c.id).filter((id) => states[id] === DOWN || states[id] === PARTIAL);
  return {
    down,
    fell: down.filter((id) => !(id in announced)),
    back: Object.keys(announced).filter((id) => !down.includes(id)),
  };
}

function names(ids) {
  return ids.map((id) => COMPONENTS.find((c) => c.id === id)?.name ?? id).join("\n");
}

function duration(seconds) {
  const m = Math.max(1, Math.round(seconds / 60));
  if (m < 60) return m === 1 ? "1 minute" : `${m} minutes`;
  const h = Math.floor(m / 60);
  return `${h} h ${m % 60} min`;
}

export function message(role, { down, fell, back }, announced, now) {
  const page = "https://shroombrew.org/status";
  const embeds = [];
  if (fell.length) {
    embeds.push({
      title: "Part of the shop is not working", url: page, color: 0xed4245,
      description: "We noticed it automatically and will post here when it is back.",
      fields: [{ name: "Not working", value: names(fell) }],
    });
  }
  if (back.length) {
    const since = Math.min(...back.map((id) => announced[id]));
    const embed = {
      title: down.length ? "Partly back" : "Everything is working again", url: page, color: 0x3ba55d,
      description: `It was down for about ${duration(now - since)}.`,
      fields: [{ name: "Working again", value: names(back) }],
    };
    if (down.length && !fell.length) embed.fields.push({ name: "Still not working", value: names(down) });
    embeds.push(embed);
  }
  return { content: `<@&${role}>`, embeds, allowed_mentions: { roles: [role] } };
}

async function call(env, method, path, body) {
  const r = await fetch(API + path, {
    method,
    headers: {
      authorization: "Bot " + env.DISCORD_TOKEN,
      "content-type": "application/json",
      "user-agent": "DiscordBot (https://shroombrew.org, 1.0)",
    },
    body: JSON.stringify(body),
    signal: AbortSignal.timeout(8000),
  });
  if (!r.ok) throw new Error(`Discord ${method} ${r.status}: ${(await r.text()).slice(0, 200)}`);
  await r.body?.cancel();
}

// announce sends what changed and returns what is announced now.
export async function announce(env, announced, states, now) {
  const change = changes(announced, states);
  if (!env.DISCORD_TOKEN || (!change.fell.length && !change.back.length)) return announced;
  const role = `/guilds/${env.DISCORD_GUILD}/roles/${env.DISCORD_ROLE}`;
  // Members cannot ping this role; it is opened for this one message.
  await call(env, "PATCH", role, { mentionable: true });
  try {
    await call(env, "POST", `/channels/${env.DISCORD_CHANNEL}/messages`, message(env.DISCORD_ROLE, change, announced, now));
  } finally {
    await call(env, "PATCH", role, { mentionable: false }).catch((err) => console.error(String(err)));
  }
  return Object.fromEntries(change.down.map((id) => [id, announced[id] ?? now]));
}
