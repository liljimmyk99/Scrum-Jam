import test from "node:test";
import assert from "node:assert/strict";
import { errorMessage, formatElapsed, shareText } from "../js/shared/format.js";
import { loadState, saveState, storageKey } from "../js/shared/storage.js";

const fake = () => {
  const m = new Map();
  return { getItem: (k) => (m.has(k) ? m.get(k) : null), setItem: (k, v) => void m.set(k, String(v)), m };
};
const D = "2026-12-11";
const any = (d) => d;

test("format helpers", () => {
  assert.equal(formatElapsed(75), "1:15");
  assert.equal(shareText("X", "done", ["a"]), "Scrum Jam · X · done\na");
  assert.equal(errorMessage("mine", { mine: "Mine." }), "Mine.");
  assert.match(errorMessage("rate_limited"), /Wait/);
});

test("state round trip, per game and date", () => {
  const s = fake();
  assert.equal(saveState(s, "g", D, { n: 1 }), true);
  assert.deepEqual(loadState(s, "g", D, any), { n: 1 });
  assert.equal(loadState(s, "g", "2026-12-12", any), null);
  assert.equal(loadState(s, "other", D, any), null);
});

test("corrupt, rejected or unusable storage gives null", () => {
  const s = fake();
  s.setItem(storageKey("g", D), "{nope");
  assert.equal(loadState(s, "g", D, any), null);
  saveState(s, "g", D, 1);
  assert.equal(loadState(s, "g", D, () => null), null);
  const throwing = { getItem() { throw new Error("no"); }, setItem() { throw new Error("no"); } };
  assert.equal(loadState(throwing, "g", D, any), null);
  assert.equal(saveState(throwing, "g", D, 1), false);
  assert.equal(saveState(null, "g", D, 1), false);
});
