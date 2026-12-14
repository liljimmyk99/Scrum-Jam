// The room page: /room.html?game=slug creates a room, /r/{code} is in one.
// This file decides which view to show; the views are in room-views/.
import { announcements, endNotice, nameStore, parseRoute, reconnectText, ROOM_MESSAGES, tokenStore, viewKey } from "./room-logic.js";
import { keepRoom, socketURL, STALE_HIDDEN_MS } from "./room-socket.js";
import { createView, joinView } from "./room-views/entry.js";
import { createFrame } from "./room-views/frame.js";
import { lobbyView } from "./room-views/lobby.js";
import { noticeView } from "./room-views/notice.js";
import { resultsView } from "./room-views/results.js";
import { roundView } from "./room-views/round.js";
import { waitingView } from "./room-views/waiting.js";
import { ApiError, request } from "./shared/api.js";
import { errorMessage } from "./shared/format.js";
import { getStorage } from "./shared/storage.js";
import { el } from "./shared/widgets.js";

const frame = createFrame(document.getElementById("room"));
const tokens = tokenStore(sessionOrNull());
const names = nameStore(getStorage());
let messages = { ...ROOM_MESSAGES };
let conn = null; // the one connection; older ones are closed, silently
let hiddenSince = null;
// A refresh after sleep is normally back before anyone needs to hear of it.
const QUIET_MS = 1500;

function sessionOrNull() {
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
}

function showCode(code) {
  frame.showError(errorMessage(code, messages));
}

/** POST a JSON body; shows the error and rethrows if it fails. */
async function post(url, body) {
  frame.showError("");
  try {
    return await request(url, { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
  } catch (err) {
    showCode(err instanceof ApiError ? err.code : "network");
    throw err;
  }
}

async function startCreate(slug) {
  let game;
  try {
    const { games } = await request("/api/rooms/games");
    game = games.find((g) => g.slug === slug);
  } catch (err) {
    showFailure(err, () => startCreate(slug));
    return;
  }
  if (!game) {
    frame.show(noticeView({ title: "Game not found", text: ROOM_MESSAGES.unknown_game }));
    return;
  }
  frame.setTitle(game.title, "New room");
  frame.show(
    createView(game, async (name) => {
      const seat = await post("/api/rooms", { game: slug, name });
      names.set(name);
      tokens.set(seat.code, seat.token);
      // Stay on this page (an unconnected seat is soon freed), but show the
      // link's address, so a reload comes back here.
      history.replaceState(null, "", `/r/${seat.code}`);
      enter(seat.code);
    }, names.get()),
  );
}

async function startJoin(code) {
  let summary;
  try {
    summary = await request(`/api/rooms/${code}`);
  } catch (err) {
    showFailure(err, () => startJoin(code));
    return;
  }
  frame.setTitle(summary.game.title, "Room link");
  if (summary.full) {
    const text = "Every seat is taken. If someone leaves, you can join.";
    frame.show(noticeView({ title: "This room is full", text, action: { label: "Try again", run: () => startJoin(code) } }));
    return;
  }
  const join = async (name) => {
    let seat;
    try {
      seat = await post(`/api/rooms/${code}/join`, { name });
    } catch (err) {
      // It filled up or ended since the lookup: say so on its own screen.
      if (err.code === "room_full" || err.code === "room_not_found") startJoin(code);
      throw err;
    }
    names.set(name);
    tokens.set(code, seat.token);
    enter(code);
  };
  frame.show(joinView(summary, join, names.get()));
}

/** A lookup that failed, as a notice. */
function showFailure(err, retry) {
  const code = err instanceof ApiError ? err.code : "network";
  if (code === "room_not_found") {
    frame.show(noticeView(endNotice(code)));
    return;
  }
  frame.show(noticeView({ title: "Could not load the room", text: errorMessage(code, messages), action: { label: "Try again", run: retry } }));
}

/** Connect to our seat and show whatever each snapshot says. */
function enter(code) {
  const link = `${location.origin}/r/${code}`;
  let previous = null;
  let key = "";
  let view = null;
  let quiet = null; // the timer before a refresh is shown
  let notified = false; // the Reconnecting notice is up

  const showDown = (reason) => {
    clearTimeout(quiet);
    quiet = null;
    frame.showError("");
    frame.setReconnecting(reconnectText(reason));
    if (!notified) frame.announce(reconnectText(reason));
    notified = true;
  };
  const clearDown = () => {
    clearTimeout(quiet);
    quiet = null;
    notified = false;
    frame.setReconnecting("");
  };
  const onDown = (reason) => {
    if (reason !== null) showDown(reason);
    else quiet ??= setTimeout(showDown, QUIET_MS, reason);
  };

  /** False if the message could not be sent. */
  const send = (message) => {
    frame.showError("");
    const sent = conn.send(message);
    if (!sent) showCode("network");
    return sent;
  };
  const rename = (name) => {
    const sent = send({ type: "rename", name });
    if (sent) names.set(name);
    return sent;
  };

  const addMessages = (more) => {
    messages = { ...ROOM_MESSAGES, ...more };
  };
  const start = (options) => send(options ? { type: "start", options } : { type: "start" });

  const build = (state) => {
    if (state.phase === "lobby") {
      return state.you.host ? lobbyView({ link, start, addMessages }) : waitingView({ rename });
    }
    if (state.phase === "results") {
      return resultsView({
        again: () => send({ type: "again" }),
        pick: (slug) => send({ type: "pick", game: slug }),
        loadGames: async () => (await request("/api/rooms/games")).games,
      });
    }
    return roundView({
      slug: state.game.slug,
      move: (move) => send({ type: "move", move }),
      announce: frame.announce,
      fail: frame.showError,
      addMessages,
    });
  };

  const onState = (state) => {
    const back = notified;
    if (quiet !== null || back) frame.showError(""); // from a send while down
    clearDown(); // before a new view takes focus
    frame.setTitle(state.game.title, "Room link");
    frame.setRole(state.you.host ? "You are the host" : `You are ${state.you.name}`);
    const next = viewKey(state);
    if (next !== key) {
      key = next;
      view = build(state);
      view.update(state);
      frame.show(view);
    } else {
      view.update(state);
    }
    const news = announcements(previous, state);
    if (back) news.unshift("Reconnected.");
    if (news.length) frame.announce(news.join(" "));
    previous = state;
  };

  const onEnd = (reason) => {
    const notice = endNotice(reason);
    if (notice.forget) tokens.clear(code);
    clearDown();
    frame.setRole("");
    // A freed seat can simply be taken again, if the room is still there.
    if (reason === "bad_token") {
      startJoin(code);
      return;
    }
    const action = notice.retry ? { label: notice.retry, run: () => enter(code) } : null;
    frame.show(noticeView({ title: notice.title, text: notice.text, action }));
  };

  conn?.close();
  frame.setReconnecting("");
  frame.show({ node: el("p", "text-muted", "Connecting…") });
  conn = keepRoom({ url: socketURL(location, code), token: tokens.get(code), onState, onError: showCode, onDown, onEnd });
}

// Phones drop the socket while asleep: try again as soon as we are back.
document.addEventListener("visibilitychange", () => {
  if (document.hidden) {
    hiddenSince = Date.now();
    return;
  }
  conn?.wake(hiddenSince !== null && Date.now() - hiddenSince >= STALE_HIDDEN_MS);
  hiddenSince = null;
});
window.addEventListener("online", () => conn?.wake(true));

const route = parseRoute(location.pathname, location.search);
if (route.kind === "create") {
  startCreate(route.game);
} else if (route.kind === "room") {
  if (tokens.get(route.code)) enter(route.code);
  else startJoin(route.code);
} else {
  frame.show(noticeView({ title: "No room here", text: "This is not a complete room link. Check it, or pick a game to start a room." }));
}
