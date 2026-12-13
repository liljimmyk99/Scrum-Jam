// Pure rules for the room page. No DOM; the wire protocol is documented in
// internal/rooms/doc.go.

const CODE_RE = /^[ABCDEFGHJKMNPQRSTUVWXYZ23456789]{6}$/;
const SLUG_RE = /^[a-z0-9-]{1,40}$/;
const AVATARS = 4;

/** The room code in upper case, or null if it cannot be one. */
export function parseCode(text) {
  const code = String(text).toUpperCase();
  return CODE_RE.test(code) ? code : null;
}

export function isSlug(text) {
  return SLUG_RE.test(String(text));
}

/**
 * What the page is for: {kind: "room", code} for /r/{code},
 * {kind: "create", game} for /room.html?game=slug, else {kind: "bad"}.
 */
export function parseRoute(pathname, search) {
  if (pathname.startsWith("/r/")) {
    const code = parseCode(pathname.slice(3).replace(/\/$/, "")); // a pasted slash
    return code ? { kind: "room", code } : { kind: "bad" };
  }
  const game = new URLSearchParams(search).get("game");
  return game !== null && isSlug(game) ? { kind: "create", game } : { kind: "bad" };
}

const tokenKey = (code) => `scrumjam:room:${code}`;

/**
 * Seat tokens, one per room code. `storage` is sessionStorage, or null if it
 * is unusable; the token is then only held until the page is left.
 */
export function tokenStore(storage) {
  const memory = new Map();
  return {
    get(code) {
      if (memory.has(code)) return memory.get(code);
      try {
        return storage.getItem(tokenKey(code)) || null;
      } catch {
        return null;
      }
    },
    set(code, token) {
      memory.set(code, token);
      try {
        storage.setItem(tokenKey(code), token);
      } catch {
        // held in memory only
      }
    },
    clear(code) {
      memory.delete(code);
      try {
        storage.removeItem(tokenKey(code));
      } catch {
        // nothing was stored
      }
    },
  };
}

const NAME_KEY = "scrumjam:name";

/**
 * The name this player last used, to fill in the next name field. `storage` is
 * localStorage, or null if it is unusable.
 */
export function nameStore(storage) {
  return {
    get() {
      try {
        return (storage.getItem(NAME_KEY) || "").slice(0, 20);
      } catch {
        return "";
      }
    },
    set(name) {
      try {
        storage.setItem(NAME_KEY, name);
      } catch {
        // not remembered
      }
    },
  };
}

export function peopleIn(n) {
  return `${n} ${n === 1 ? "person" : "people"} already in`;
}

/** The Join screen's words, from the GET /api/rooms/{code} body. */
export function joinCopy({ host, phase }) {
  const invite = host ? `${host} invited you to` : "You are invited to";
  if (phase === "round") {
    return { invite, action: "Join and watch", note: "A round is under way. You can watch it now and play in the next one." };
  }
  if (phase === "results") {
    return { invite, action: "Join the room", note: "A round has just finished. Join now to play in the next one." };
  }
  return { invite, action: "Join the room", note: "" };
}

export const ROOM_MESSAGES = {
  unknown_game: "That game is not available.",
  invalid_name: "Enter a name of 1 to 20 characters.",
  room_not_found: "This room has ended, or the link is wrong.",
  room_full: "This room is full.",
  too_many_rooms: "Too many rooms are open. Try again in a few minutes.",
  shutting_down: "The server is restarting. Try again in a moment.",
  not_host: "Only the host can do that.",
  wrong_phase: "Not right now.",
  not_enough_players: "Not enough players to start yet.",
  not_playing: "You are watching this round.",
  invalid_move: "That move was not accepted.",
};

const RETRY_MAX_MS = 10000;
const RATE_LIMITED_MS = 30000;

/**
 * How long to wait before reconnect number `attempt` (0 first): about 1, 2, 4,
 * 8 then 10 s, spread by a quarter either way so a room does not return all at
 * once, and never over 10 s.
 */
export function reconnectDelay(attempt, random = Math.random) {
  const base = Math.min(1000 * 2 ** attempt, RETRY_MAX_MS);
  return Math.min(Math.round(base * (0.75 + random() / 2)), RETRY_MAX_MS);
}

/**
 * What to do when a connection ends. `reason` is a closed reason, the error
 * code of a refused auth, or "lost". Null means stop; else reconnect after at
 * least `minDelay` ms. Never retry a wrong code or token: the server counts
 * them against the whole address.
 */
export function retryPlan(reason) {
  switch (reason) {
    case "lost":
    case "shutdown":
    case "shutting_down":
    case "internal_error":
      return { minDelay: 0 };
    case "rate_limited":
      return { minDelay: RATE_LIMITED_MS };
    default:
      return null;
  }
}

/** The notice shown over the last screen while reconnecting. */
export function reconnectText(reason) {
  switch (reason) {
    case "shutdown":
    case "shutting_down":
      return "The server is restarting. Reconnecting…";
    case "rate_limited":
      return "Too many tries from your network. Reconnecting shortly…";
    default:
      return "Connection lost. Reconnecting…";
  }
}

/**
 * What to show when the connection is over for good (see retryPlan). `forget`
 * means the seat is gone, so drop its token; `retry` is the label of a button
 * that connects again, or null.
 */
export function endNotice(reason) {
  switch (reason) {
    case "expired":
    case "room_not_found":
      return {
        title: "This room has ended",
        text: "The link has expired or is wrong. Ask for a new one, or start a room of your own.",
        forget: true,
        retry: null,
      };
    case "bad_token":
      return { title: "Your seat was freed", text: "Join the room again.", forget: true, retry: null };
    case "left":
      return { title: "You left the room", text: "", forget: true, retry: null };
    case "replaced":
      return { title: "Open somewhere else", text: "This seat is now in use in another tab.", forget: false, retry: "Use it here" };
    default:
      return { title: "Connection lost", text: "Your seat is kept while the room is open.", forget: false, retry: "Reconnect" };
  }
}

/** The first character of a name, for its avatar. */
export function initial(name) {
  return (Array.from(String(name))[0] || "?").toUpperCase();
}

/** A stable avatar color number (0 to 3) for a player id like "p3". */
export function avatarIndex(id) {
  const n = Number.parseInt(String(id).replace(/\D/g, ""), 10) || 1;
  return (n - 1) % AVATARS;
}

export function hostName(state) {
  const host = state.players.find((p) => p.host);
  return host ? host.name : "the host";
}

/** What changed between two snapshots, as sentences for screen readers. */
export function announcements(prev, next) {
  if (!prev) return [];
  const out = [];
  const before = new Set(prev.players.map((p) => p.id));
  const after = new Set(next.players.map((p) => p.id));
  for (const p of next.players) if (!before.has(p.id)) out.push(`${p.name} joined.`);
  for (const p of prev.players) if (!after.has(p.id)) out.push(`${p.name} left.`);
  if (prev.you.name !== next.you.name) out.push(`Your name is now ${next.you.name}.`);
  const oldHost = prev.players.find((p) => p.host);
  const newHost = next.players.find((p) => p.host);
  if (oldHost && newHost && oldHost.id !== newHost.id) {
    out.push(newHost.id === next.you.id ? "You are now the host." : `${newHost.name} is now the host.`);
  }
  if (prev.phase !== next.phase) {
    if (next.phase === "round") out.push("The round has started.");
    else if (next.phase === "results") out.push("The round is over.");
    else out.push("Back in the lobby.");
  }
  return out;
}

/**
 * Whether focus was lost: `active` is what has it now, and it is nothing, the
 * page itself, removed, disabled or hidden.
 */
export function focusLost(active) {
  if (!active || active.tagName === "BODY" || !active.isConnected) return true;
  return Boolean(active.disabled) || active.closest("[hidden]") !== null;
}

/**
 * The words over the final scores. `scores` is best first, as the server sends
 * them; `you` is the reader's player id. Returns {eyebrow, headline}.
 */
export function winnerSummary(scores, you) {
  const best = scores[0]?.points ?? 0;
  if (best <= 0) return { eyebrow: "Final scores", headline: scores.length ? "Nobody scored this round." : "No scores this round." };
  const top = scores.filter((s) => s.points === best);
  const me = top.some((s) => s.id === you);
  if (top.length === 1) {
    return { eyebrow: "Winner", headline: me ? `You take it with ${best}.` : `${top[0].name} takes it with ${best}.` };
  }
  const names = top.filter((s) => s.id !== you).map((s) => s.name);
  if (me) names.unshift("You");
  let who;
  if (names.length <= 3) who = `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`;
  else who = me ? `You and ${names.length - 1} others` : `${names.length} players`;
  return { eyebrow: "Tie", headline: `${who} tie with ${best}.` };
}

/**
 * The scoreboard's rows. Equal points share a place (1, 1, 3); `max` is what a
 * full bar stands for, never 0.
 */
export function rankRows(scores, you) {
  const best = scores[0]?.points ?? 0;
  let place = 0;
  return scores.map((s, i) => {
    if (i === 0 || s.points !== scores[i - 1].points) place = i + 1;
    return {
      id: s.id,
      name: s.name,
      you: s.id === you,
      place,
      points: s.points,
      value: Math.max(s.points, 0),
      max: Math.max(best, 1),
      winner: best > 0 && s.points === best,
    };
  });
}

/** The room games the host could change to. */
export function otherGames(games, slug) {
  return games.filter((g) => g.slug !== slug && isSlug(g.slug));
}

/** The results highlights as lines of text. */
export function highlightLines(results) {
  const names = new Map(results.scores.map((s) => [s.id, s.name]));
  return results.highlights.map((h) => {
    const rest = [names.get(h.playerId), h.text].filter(Boolean).join(", ");
    return rest ? `${h.label}: ${rest}` : h.label;
  });
}

/** Which view a snapshot belongs to; a new key means a fresh view. */
export function viewKey(state) {
  // The host has the lobby and everyone else the waiting screen.
  if (state.phase === "lobby") return `lobby:${state.game.slug}:${state.you.host ? "host" : "guest"}`;
  return `${state.phase}:${state.game.slug}:${state.round}`;
}
