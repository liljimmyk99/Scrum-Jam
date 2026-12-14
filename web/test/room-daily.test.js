import test from "node:test";
import assert from "node:assert/strict";
import { actionText, cleanGuess, dayChoices, groupsNote, MAX_DAYS, puzzleLabel, tileRows } from "../js/rooms/daily-logic.js";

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

test("the puzzle label names the day", () => {
  assert.equal(puzzleLabel({ title: "Guess the Word", today: true, date: "2026-12-13" }), "Guess the Word · Today's puzzle");
  assert.equal(puzzleLabel({ title: "Guess the Word", today: false, date: "2026-12-11" }), "Guess the Word · Puzzle for Fri, Dec 11, 2026");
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

test("actions read as text", () => {
  assert.equal(actionText("guess-the-word", "CRANE"), "CRANE");
  assert.equal(actionText("guess-the-equation", "6*9-7=47"), "6×9-7=47");
  assert.equal(actionText("group-the-words", ["CARD", "KEY"]), "CARD, KEY");
  assert.equal(actionText("guess-the-word", null), "");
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
