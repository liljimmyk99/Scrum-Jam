import test from "node:test";
import assert from "node:assert/strict";
import {
  announcements,
  avatarIndex,
  endNotice,
  focusLost,
  highlightLines,
  initial,
  joinCopy,
  nameStore,
  otherGames,
  parseCode,
  parseRoute,
  peopleIn,
  rankRows,
  reconnectDelay,
  reconnectText,
  retryPlan,
  tokenStore,
  viewKey,
  winnerSummary,
} from "../js/room-logic.js";
import { AUTH_TIMEOUT_MS, connectRoom, keepRoom, REPLY_TIMEOUT_MS, socketURL } from "../js/room-socket.js";

test("codes and routes", () => {
  assert.equal(parseCode("abc234"), "ABC234");
  for (const bad of ["", "ABC23", "ABC2345", "ABC10O", "ABC23/", "../../x"]) assert.equal(parseCode(bad), null, bad);
  assert.deepEqual(parseRoute("/r/abc234", ""), { kind: "room", code: "ABC234" });
  assert.deepEqual(parseRoute("/r/abc234/x", ""), { kind: "bad" });
  assert.deepEqual(parseRoute("/r/abc234/", ""), { kind: "room", code: "ABC234" });
  assert.deepEqual(parseRoute("/r/", ""), { kind: "bad" });
  assert.deepEqual(parseRoute("/room.html", "?game=tap"), { kind: "create", game: "tap" });
  assert.deepEqual(parseRoute("/room.html", ""), { kind: "bad" });
  assert.deepEqual(parseRoute("/room.html", "?game=../x"), { kind: "bad" });
});

test("seat tokens are kept per code", () => {
  const m = new Map();
  const storage = { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => void m.set(k, v), removeItem: (k) => void m.delete(k) };
  tokenStore(storage).set("ABC234", "t1");
  const later = tokenStore(storage);
  assert.equal(later.get("ABC234"), "t1");
  assert.equal(later.get("XYZ234"), null);
  later.clear("ABC234");
  assert.equal(later.get("ABC234"), null);
});

test("unusable storage still holds the token for this page", () => {
  const store = tokenStore(null);
  assert.equal(store.get("ABC234"), null);
  store.set("ABC234", "t1");
  assert.equal(store.get("ABC234"), "t1");
  store.clear("ABC234");
  assert.equal(store.get("ABC234"), null);
});

test("what an ended connection does with the seat", () => {
  for (const reason of ["expired", "left", "room_not_found", "bad_token"]) {
    assert.equal(endNotice(reason).forget, true, reason);
    assert.equal(endNotice(reason).retry, null, reason);
  }
  for (const reason of ["lost", "replaced"]) {
    assert.equal(endNotice(reason).forget, false, reason);
    assert.ok(endNotice(reason).retry, reason);
  }
});

test("avatars", () => {
  assert.equal(initial("priya"), "P");
  assert.equal(initial("🎲 Sam"), "🎲");
  assert.equal(avatarIndex("p1"), 0);
  assert.equal(avatarIndex("p6"), 1);
});

const player = (id, name, host = false) => ({ id, name, host, connected: true });
const snap = (phase, players, you = "p2") => ({ phase, players, you: { id: you }, game: { slug: "tap" }, round: 1 });

test("announcements", () => {
  const a = snap("lobby", [player("p1", "Jo", true), player("p2", "Sam")]);
  assert.deepEqual(announcements(null, a), []);
  assert.deepEqual(announcements(a, a), []);
  const b = snap("lobby", [player("p2", "Sam", true), player("p3", "Al")]);
  assert.deepEqual(announcements(a, b), ["Al joined.", "Jo left.", "You are now the host."]);
  assert.deepEqual(announcements(a, snap("round", a.players)), ["The round has started."]);
});

test("a rename of your own is announced", () => {
  const a = snap("lobby", [player("p2", "Sam")]);
  const b = { ...a, you: { id: "p2", name: "Sammy" } };
  assert.deepEqual(announcements(a, b), ["Your name is now Sammy."]);
});

test("the last name used is remembered", () => {
  const m = new Map();
  const storage = { getItem: (k) => m.get(k) ?? null, setItem: (k, v) => void m.set(k, v) };
  assert.equal(nameStore(storage).get(), "");
  nameStore(storage).set("Priya");
  assert.equal(nameStore(storage).get(), "Priya");
  nameStore(null).set("Priya");
  assert.equal(nameStore(null).get(), "");
});

test("what the join screen says", () => {
  assert.equal(peopleIn(1), "1 person already in");
  assert.equal(peopleIn(4), "4 people already in");
  assert.deepEqual(joinCopy({ host: "Jo", phase: "lobby" }), { invite: "Jo invited you to", action: "Join the room", note: "" });
  assert.equal(joinCopy({ phase: "lobby" }).invite, "You are invited to");
  assert.equal(joinCopy({ host: "Jo", phase: "round" }).action, "Join and watch");
  assert.match(joinCopy({ host: "Jo", phase: "results" }).note, /next one/);
});

test("a new view per lobby, round and result", () => {
  assert.equal(viewKey(snap("lobby", [])), "lobby:tap:guest");
  const host = snap("lobby", []);
  host.you.host = true;
  assert.equal(viewKey(host), "lobby:tap:host");
  assert.notEqual(viewKey(snap("round", [])), viewKey(snap("results", [])));
});

test("highlight lines", () => {
  const results = {
    scores: [{ id: "p1", name: "Jo", points: 3 }],
    highlights: [{ label: "Fastest finger", playerId: "p1" }, { label: "Odd one", text: "cat" }, { label: "Done" }],
  };
  assert.deepEqual(highlightLines(results), ["Fastest finger: Jo", "Odd one: cat", "Done"]);
});

const score = (id, name, points) => ({ id, name, points });

test("winner headline", () => {
  const jo = score("p1", "Jo", 3);
  const sam = score("p2", "Sam", 2);
  assert.deepEqual(winnerSummary([jo, sam], "p2"), { eyebrow: "Winner", headline: "Jo takes it with 3." });
  assert.equal(winnerSummary([jo, sam], "p1").headline, "You take it with 3.");
  assert.equal(winnerSummary([], "p1").headline, "No scores this round.");
  assert.equal(winnerSummary([score("p1", "Jo", 0), score("p2", "Sam", 0)], "p1").headline, "Nobody scored this round.");
});

test("tied winners", () => {
  const tied = ["Jo", "Sam", "Al", "Kim"].map((name, i) => score(`p${i + 1}`, name, 5));
  assert.deepEqual(winnerSummary(tied.slice(0, 2), "p9"), { eyebrow: "Tie", headline: "Jo and Sam tie with 5." });
  assert.equal(winnerSummary(tied.slice(0, 2), "p2").headline, "You and Jo tie with 5.");
  assert.equal(winnerSummary(tied.slice(0, 3), "p9").headline, "Jo, Sam and Al tie with 5.");
  assert.equal(winnerSummary(tied, "p9").headline, "4 players tie with 5.");
  assert.equal(winnerSummary(tied, "p1").headline, "You and 3 others tie with 5.");
});

test("ranked rows", () => {
  const rows = rankRows([score("p1", "Jo", 4), score("p2", "Sam", 4), score("p3", "Al", 1)], "p2");
  assert.deepEqual(rows.map((r) => [r.place, r.winner, r.you, r.value, r.max]), [
    [1, true, false, 4, 4],
    [1, true, true, 4, 4],
    [3, false, false, 1, 4],
  ]);
  const zero = rankRows([score("p1", "Jo", 0)], "p1");
  assert.equal(zero[0].winner, false);
  assert.equal(zero[0].max, 1);
});

test("games the host can change to", () => {
  const games = [{ slug: "tap" }, { slug: "quiz" }, { slug: "../x" }];
  assert.deepEqual(otherGames(games, "tap"), [{ slug: "quiz" }]);
  assert.deepEqual(otherGames([{ slug: "tap" }], "tap"), []);
});

/** Timers that only run when told to. */
function fakeTimers() {
  const pending = new Map();
  let id = 0;
  return {
    setTimeout(f, ms) {
      pending.set(++id, { f, ms });
      return id;
    },
    clearTimeout: (t) => void pending.delete(t),
    delays: () => [...pending.values()].map((t) => t.ms),
    run() {
      const [key, t] = pending.entries().next().value;
      pending.delete(key);
      t.f();
    },
  };
}

function fakeSocket() {
  const sent = [];
  let socket;
  class Fake {
    constructor(url) {
      this.url = url;
      this.listeners = {};
      socket = this;
    }
    addEventListener(type, f) {
      this.listeners[type] = f;
    }
    send(data) {
      sent.push(JSON.parse(data));
    }
    close() {}
    emit(type, message) {
      this.listeners[type]?.(message === undefined ? {} : { data: JSON.stringify(message) });
    }
  }
  const log = [];
  const timers = fakeTimers();
  const conn = connectRoom({
    timers,
    url: socketURL({ protocol: "https:", host: "jam.test" }, "ABC234"),
    token: "secret",
    onState: (s) => log.push(["state", s.phase]),
    onError: (c) => log.push(["error", c]),
    onEnd: (r) => log.push(["end", r]),
    WebSocketImpl: Fake,
  });
  return { conn, socket, sent, log, timers };
}

test("socket: the token is the first message, never in the URL", () => {
  const { conn, socket, sent, log } = fakeSocket();
  assert.equal(socket.url, "wss://jam.test/api/rooms/ABC234/ws");
  assert.equal(conn.send({ type: "start" }), false);
  socket.emit("open");
  assert.deepEqual(sent, [{ type: "auth", token: "secret" }]);
  socket.emit("message", { type: "state", phase: "lobby" });
  assert.equal(conn.send({ type: "start" }), true);
  socket.emit("message", { type: "error", code: "not_host" });
  socket.emit("message", { type: "closed", reason: "expired" });
  socket.emit("close");
  assert.deepEqual(log, [["state", "lobby"], ["error", "not_host"], ["end", "expired"]]);
  assert.equal(conn.send({ type: "start" }), false);
});

test("socket: a refused auth or a drop ends once", () => {
  const refused = fakeSocket();
  refused.socket.emit("message", { type: "error", code: "bad_token" });
  refused.socket.emit("close");
  assert.deepEqual(refused.log, [["end", "bad_token"]]);
  const dropped = fakeSocket();
  dropped.socket.emit("close");
  assert.deepEqual(dropped.log, [["end", "lost"]]);
  const closed = fakeSocket();
  closed.conn.close();
  closed.socket.emit("close");
  assert.deepEqual(closed.log, []);
});

test("reconnect backoff", () => {
  const middle = () => 0.5;
  assert.deepEqual([0, 1, 2, 3, 4, 20].map((n) => reconnectDelay(n, middle)), [1000, 2000, 4000, 8000, 10000, 10000]);
  assert.equal(reconnectDelay(0, () => 0), 750);
  assert.equal(reconnectDelay(0, () => 1), 1250);
  assert.equal(reconnectDelay(9, () => 1), 10000);
});

test("what is retried", () => {
  for (const reason of ["lost", "shutdown", "shutting_down", "internal_error"]) assert.deepEqual(retryPlan(reason), { minDelay: 0 }, reason);
  assert.ok(retryPlan("rate_limited").minDelay >= 30000);
  for (const reason of ["expired", "left", "replaced", "room_not_found", "bad_token", "auth_required", "new_reason"]) {
    assert.equal(retryPlan(reason), null, reason);
  }
  assert.match(reconnectText("shutdown"), /restarting/);
  assert.match(reconnectText("lost"), /Reconnecting/);
});

test("socket: silence after auth or a message is a lost connection", () => {
  const unanswered = fakeSocket();
  assert.deepEqual(unanswered.timers.delays(), [AUTH_TIMEOUT_MS]);
  unanswered.timers.run();
  assert.deepEqual(unanswered.log, [["end", "lost"]]);

  const live = fakeSocket();
  live.socket.emit("message", { type: "state", phase: "lobby" });
  assert.deepEqual(live.timers.delays(), []);
  live.conn.send({ type: "start" });
  live.conn.send({ type: "start" });
  assert.deepEqual(live.timers.delays(), [REPLY_TIMEOUT_MS]);
  live.socket.emit("message", { type: "error", code: "not_host" });
  assert.deepEqual(live.timers.delays(), []);
  live.conn.send({ type: "start" });
  live.timers.run();
  assert.deepEqual(live.log.at(-1), ["end", "lost"]);
});

function fakeRoom() {
  const sockets = [];
  class Fake {
    constructor() {
      this.listeners = {};
      this.closed = false;
      sockets.push(this);
    }
    addEventListener(type, f) {
      this.listeners[type] = f;
    }
    send() {}
    close() {
      this.closed = true;
    }
    emit(type, message) {
      this.listeners[type]?.(message === undefined ? {} : { data: JSON.stringify(message) });
    }
  }
  const log = [];
  const timers = fakeTimers();
  const room = keepRoom({
    url: "ws://jam.test",
    token: "secret",
    WebSocketImpl: Fake,
    timers,
    random: () => 0.5,
    onState: (s) => log.push(["state", s.phase]),
    onError: (c) => log.push(["error", c]),
    onDown: (r) => log.push(["down", r]),
    onEnd: (r) => log.push(["end", r]),
  });
  const last = () => sockets.at(-1);
  const state = () => last().emit("message", { type: "state", phase: "lobby" });
  return { room, sockets, last, state, log, timers };
}

test("keepRoom: drops are retried with a growing wait, reset by a state", () => {
  const r = fakeRoom();
  r.state();
  const waits = [];
  for (let i = 0; i < 5; i++) {
    r.last().emit("close");
    waits.push(...r.timers.delays());
    r.timers.run();
  }
  assert.deepEqual(waits, [1000, 2000, 4000, 8000, 10000]);
  r.state();
  r.last().emit("close");
  assert.deepEqual(r.timers.delays(), [1000]);
  assert.deepEqual(r.log.at(-1), ["down", "lost"]);
});

test("keepRoom: a restart ends at the expired room, and stops there", () => {
  const r = fakeRoom();
  r.state();
  r.last().emit("message", { type: "closed", reason: "shutdown" });
  r.timers.run();
  r.last().emit("message", { type: "error", code: "room_not_found" });
  assert.deepEqual(r.log.slice(1), [["down", "shutdown"], ["end", "room_not_found"]]);
  r.room.wake(true);
  assert.equal(r.sockets.length, 2);
  assert.deepEqual(r.timers.delays(), []);
});

test("keepRoom: waking retries now, or replaces a stale connection", () => {
  const r = fakeRoom();
  r.state();
  r.room.wake(false);
  assert.equal(r.sockets.length, 1);
  r.room.wake(true);
  assert.equal(r.sockets.length, 2);
  assert.ok(r.sockets[0].closed);
  assert.deepEqual(r.log.at(-1), ["down", null]);
  r.state();
  r.last().emit("close");
  r.room.wake(false);
  assert.equal(r.sockets.length, 3);
  assert.equal(r.timers.delays().length, 1); // only the new socket's auth timer
});

test("keepRoom: waking does not cut a rate limit wait short; close stops", () => {
  const r = fakeRoom();
  r.last().emit("message", { type: "error", code: "rate_limited" });
  r.room.wake(true);
  assert.equal(r.sockets.length, 1);
  assert.deepEqual(r.timers.delays(), [30000]);
  r.room.close();
  assert.deepEqual(r.timers.delays(), []);
});

test("focusLost: nothing, the page, removed, disabled or hidden", () => {
  const node = (extra) => ({ tagName: "BUTTON", isConnected: true, closest: () => null, ...extra });
  assert.equal(focusLost(node()), false);
  assert.equal(focusLost(null), true);
  assert.equal(focusLost(node({ tagName: "BODY" })), true);
  assert.equal(focusLost(node({ isConnected: false })), true);
  assert.equal(focusLost(node({ disabled: true })), true);
  assert.equal(focusLost(node({ closest: () => ({}) })), true);
});
