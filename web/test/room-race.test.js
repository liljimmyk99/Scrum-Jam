import test from "node:test";
import assert from "node:assert/strict";
import { defaultOptions, finishNews, formatMs, standingText, statusLine } from "../js/rooms/race-logic.js";

const setup = { games: [{ slug: "guess-the-word", title: "Guess the Word" }, { slug: "group-the-words", title: "Group the Words" }], minutes: [3, 5, 10], defaultMinutes: 5 };

test("the host starts from the defaults", () => {
  assert.deepEqual(defaultOptions(setup), { game: "guess-the-word", date: "", minutes: 5 });
});

test("times and standings read in words", () => {
  assert.equal(formatMs(0), "0:00.0");
  assert.equal(formatMs(83456), "1:23.4");
  assert.equal(standingText({ status: "solved", ms: 30000, moves: 3 }), "Solved · 0:30.0 · 3 guesses");
  assert.equal(standingText({ status: "playing", moves: 1 }), "Playing · 1 guess");
  assert.equal(standingText({ status: "failed", ms: 61000, moves: 6 }), "Out of tries · 1:01.0 · 6 guesses");
});

test("the status line follows the player", () => {
  const view = { over: false, standings: [{ id: "a", status: "solved", ms: 30000, moves: 2 }] };
  assert.equal(statusLine(view, "w"), "You are watching this race.");
  assert.equal(statusLine({ ...view, over: true }, "w"), "The race is over.");
  assert.equal(statusLine({ ...view, you: { status: "solved", actions: ["A", "B"] } }, "a"), "You solved it in 0:30.0 with 2 guesses.");
  assert.equal(statusLine({ ...view, you: { status: "playing", actions: [] } }, "a"), "Solve it before the clock runs out.");
  assert.equal(statusLine({ ...view, over: true, you: { status: "playing", actions: [] } }, "a"), "Time is up.");
  assert.match(statusLine({ ...view, you: { status: "failed", actions: [] } }, "a"), /^Out of tries/);
});

test("finishers are announced once", () => {
  const before = { standings: [{ id: "a", status: "playing" }, { id: "b", status: "playing" }] };
  const after = { standings: [{ id: "a", status: "solved", ms: 1500 }, { id: "b", status: "failed", ms: 9000 }] };
  const name = (s) => s.id.toUpperCase();
  assert.deepEqual(finishNews(null, after, name), []);
  assert.deepEqual(finishNews(before, after, name), ["A solved it in 0:01.5.", "B is out of tries."]);
  assert.deepEqual(finishNews(after, after, name), []);
});
