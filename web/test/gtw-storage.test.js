import test from "node:test";
import assert from "node:assert/strict";
import { getStorage, loadGame, saveGame, storageKey } from "../js/gtw-storage.js";
import { applyGuess, newGame } from "../js/gtw-state.js";

function fakeStorage(initial = {}) {
  const m = new Map(Object.entries(initial));
  return {
    getItem: (k) => (m.has(k) ? m.get(k) : null),
    setItem: (k, v) => void m.set(k, String(v)),
    raw: m,
  };
}
const throwing = {
  getItem() {
    throw new Error("SecurityError");
  },
  setItem() {
    throw new Error("QuotaExceededError");
  },
};

const D = "2026-12-11";
const miss = ["absent", "absent", "present", "absent", "correct"];
const hit = ["correct", "correct", "correct", "correct", "correct"];

test("key format", () => {
  assert.equal(storageKey(D), "scrumjam:guess-the-word:2026-12-11");
});

test("round trip mid-game", () => {
  const s = fakeStorage();
  const g = applyGuess(newGame(D), "CRANE", { result: miss, solved: false });
  assert.equal(saveGame(s, g), true);
  assert.deepEqual(loadGame(s, D), g);
});

test("round trip won and lost", () => {
  const s = fakeStorage();
  const won = applyGuess(newGame(D), "IVORY", { result: hit, solved: true, answer: "IVORY" });
  saveGame(s, won);
  assert.deepEqual(loadGame(s, D), won);

  let lost = newGame("2026-12-12");
  for (let i = 0; i < 6; i++) lost = applyGuess(lost, "CRANE", { result: miss, solved: false, answer: "IVORY" });
  saveGame(s, lost);
  const back = loadGame(s, "2026-12-12");
  assert.equal(back.status, "lost");
  assert.equal(back.answer, "IVORY");
});

test("nothing saved, other dates are independent", () => {
  const s = fakeStorage();
  assert.equal(loadGame(s, D), null);
  saveGame(s, applyGuess(newGame(D), "CRANE", { result: miss, solved: false }));
  assert.equal(loadGame(s, "2026-12-12"), null);
});

test("corrupted data is rejected", () => {
  const good = { v: 1, date: D, rows: [{ guess: "CRANE", result: miss }], status: "playing", answer: null };
  const bad = [
    "not json{",
    "null",
    "[]",
    '"str"',
    JSON.stringify({ ...good, v: 2 }),
    JSON.stringify({ ...good, date: "2026-12-12" }),
    JSON.stringify({ ...good, rows: "x" }),
    JSON.stringify({ ...good, rows: [{ guess: "crane", result: miss }] }),
    JSON.stringify({ ...good, rows: [{ guess: "CRANES", result: miss }] }),
    JSON.stringify({ ...good, rows: [{ guess: "CRANE", result: ["correct", "wrong", "absent", "absent", "absent"] }] }),
    JSON.stringify({ ...good, rows: [{ guess: "CRANE", result: miss.slice(1) }] }),
    JSON.stringify({ ...good, rows: Array(7).fill({ guess: "CRANE", result: miss }) }),
    JSON.stringify({ ...good, status: "won" }), // last row not all correct
    JSON.stringify({ ...good, status: "lost" }), // too few rows
    JSON.stringify({ ...good, status: "bogus" }),
    JSON.stringify({ ...good, rows: [{ guess: "IVORY", result: hit }] }), // playing but solved
  ];
  for (const raw of bad) {
    assert.equal(loadGame(fakeStorage({ [storageKey(D)]: raw }), D), null, raw);
  }
  // sanity: the good one loads
  assert.ok(loadGame(fakeStorage({ [storageKey(D)]: JSON.stringify(good) }), D));
});

test("a lost game needs a valid answer", () => {
  const rows = Array(6).fill({ guess: "CRANE", result: miss });
  const raw = JSON.stringify({ v: 1, date: D, rows, status: "lost", answer: null });
  assert.equal(loadGame(fakeStorage({ [storageKey(D)]: raw }), D), null);
});

test("throwing or missing storage never throws", () => {
  const g = applyGuess(newGame(D), "CRANE", { result: miss, solved: false });
  assert.equal(saveGame(throwing, g), false);
  assert.equal(loadGame(throwing, D), null);
  assert.equal(saveGame(null, g), false);
  assert.equal(loadGame(null, D), null);
  assert.equal(loadGame(fakeStorage(), "../../etc"), null);
  assert.equal(saveGame(fakeStorage(), { ...g, date: "bad" }), false);
});

test("getStorage tolerates a missing or throwing window", () => {
  assert.equal(getStorage(), null); // no window in node
  globalThis.window = {
    get localStorage() {
      throw new Error("denied");
    },
  };
  assert.equal(getStorage(), null);
  delete globalThis.window;
});
