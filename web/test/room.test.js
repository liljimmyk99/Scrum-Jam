import test from "node:test";
import assert from "node:assert/strict";
import {
  announcements,
  avatarIndex,
  endNotice,
  highlightLines,
  initial,
  joinCopy,
  nameStore,
  parseCode,
  parseRoute,
  peopleIn,
  tokenStore,
  viewKey,
} from "../js/room-logic.js";
import { connectRoom, socketURL } from "../js/room-socket.js";

test("codes and routes", () => {
  assert.equal(parseCode("abc234"), "ABC234");
  for (const bad of ["", "ABC23", "ABC2345", "ABC10O", "ABC23/", "../../x"]) assert.equal(parseCode(bad), null, bad);
  assert.deepEqual(parseRoute("/r/abc234", ""), { kind: "room", code: "ABC234" });
  assert.deepEqual(parseRoute("/r/abc234/x", ""), { kind: "bad" });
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
  for (const reason of ["lost", "replaced", "shutdown", "rate_limited"]) {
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
  const conn = connectRoom({
    url: socketURL({ protocol: "https:", host: "jam.test" }, "ABC234"),
    token: "secret",
    onState: (s) => log.push(["state", s.phase]),
    onError: (c) => log.push(["error", c]),
    onEnd: (r) => log.push(["end", r]),
    WebSocketImpl: Fake,
  });
  return { conn, socket, sent, log };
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
