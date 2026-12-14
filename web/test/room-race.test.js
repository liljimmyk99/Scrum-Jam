import test from "node:test";
import assert from "node:assert/strict";
import {
  cleanGuess,
  dayChoices,
  defaultOptions,
  finishNews,
  formatMs,
  MAX_DAYS,
  puzzleLabel,
  standingText,
  statusLine,
  tileRows,
  groupsNote,
} from "../js/rooms/race-logic.js";

const setup = { games: [{ slug: "guess-the-word", title: "Guess the Word" }, { slug: "group-the-words", title: "Group the Words" }], minutes: [3, 5, 10], defaultMinutes: 5 };

test("the host starts from the defaults", () => {
  assert.deepEqual(defaultOptions(setup), { game: "guess-the-word", date: "", minutes: 5 });
});

test("days come from the archive for the chosen game", () => {
  const archive = { today: "2026-12-13", games: [{ slug: "guess-the-word", dates: ["2026-12-12", "2026-12-11"] }] };
  assert.deepEqual(dayChoices(archive, "guess-the-word"), [
    { value: "", label: "Today" },
    { value: "2026-12-12", label: "Sat, Dec 12, 2026" },
    { value: "2026-12-11", label: "Fri, Dec 11, 2026" },
  ]);
  assert.deepEqual(dayChoices(archive, "group-the-words"), [{ value: "", label: "Today" }]);
  assert.deepEqual(dayChoices(null, "guess-the-word"), [{ value: "", label: "Today" }]);
  const many = { games: [{ slug: "x", dates: Array.from({ length: 50 }, (_, i) => `2026-01-${String((i % 28) + 1).padStart(2, "0")}`) }] };
  assert.equal(dayChoices(many, "x").length, MAX_DAYS + 1);
});

test("times and standings read in words", () => {
  assert.equal(formatMs(0), "0:00.0");
  assert.equal(formatMs(83456), "1:23.4");
  assert.equal(standingText({ status: "solved", ms: 30000, moves: 3 }), "Solved · 0:30.0 · 3 guesses");
  assert.equal(standingText({ status: "playing", moves: 1 }), "Playing · 1 guess");
  assert.equal(standingText({ status: "failed", ms: 61000, moves: 6 }), "Out of tries · 1:01.0 · 6 guesses");
  assert.equal(puzzleLabel({ title: "Guess the Word", today: true, date: "2026-12-13" }), "Guess the Word · Today's puzzle");
  assert.equal(puzzleLabel({ title: "Guess the Word", today: false, date: "2026-12-11" }), "Guess the Word · Puzzle for Fri, Dec 11, 2026");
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

test("typed guesses are cleaned the way the server takes them", () => {
  assert.equal(cleanGuess("guess-the-word", " crane "), "CRANE");
  assert.equal(cleanGuess("guess-the-word", "cran"), null);
  assert.equal(cleanGuess("guess-the-word", "cr4ne"), null);
  assert.equal(cleanGuess("guess-the-equation", "6×9-7=47"), "6*9-7=47");
  assert.equal(cleanGuess("guess-the-equation", "6x9 - 7 = 47"), "6*9-7=47");
  assert.equal(cleanGuess("guess-the-equation", "48÷6+1="), null); // 7 characters
  assert.equal(cleanGuess("group-the-words", "A"), null);
});

test("tile rows pair each guess with its scores", () => {
  assert.deepEqual(tileRows(undefined), []);
  assert.deepEqual(tileRows({ actions: [], reply: null }), []);
  const you = { actions: ["CRANE"], reply: { results: [["correct", "absent", "absent", "present", "absent"]] } };
  assert.deepEqual(tileRows(you), [{ text: "CRANE", results: you.reply.results[0] }]);
});

test("the groups note says one away", () => {
  assert.equal(groupsNote(null, 4), "Mistakes left: 4");
  const miss = { status: "playing", mistakesLeft: 3, results: [{ group: -1, oneAway: true }] };
  assert.equal(groupsNote(miss, 4), "One away. Mistakes left: 3");
  assert.equal(groupsNote({ ...miss, results: [{ group: 2, oneAway: false }] }, 4), "Mistakes left: 3");
  assert.equal(groupsNote({ ...miss, status: "lost", mistakesLeft: 0 }, 4), "Mistakes left: 0");
});
