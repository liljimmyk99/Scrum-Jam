import test from "node:test";
import assert from "node:assert/strict";
import {
  cluesInText,
  removedText,
  resultText,
  roleOf,
  scoreText,
  sentText,
  surviveText,
  waitingForGuess,
} from "../js/rooms/one-clue-each-logic.js";

test("the header counts points", () => {
  assert.equal(scoreText({ turn: 2, total: 5, points: 1 }), "Round 2 of 5 · 1 point so far");
  assert.match(scoreText({ turn: 3, total: 5, points: 0 }), /0 points/);
});

test("roles come from the snapshot", () => {
  const view = { guesser: { id: "a" } };
  assert.equal(roleOf(view, { you: { id: "a", playing: true } }), "guesser");
  assert.equal(roleOf(view, { you: { id: "b", playing: true } }), "giver");
  assert.equal(roleOf(view, { you: { id: "b", playing: false } }), "watcher");
});

test("clues are counted and listed", () => {
  const clues = [{ text: "race" }, { text: "fast", removed: true }, { text: "agile" }];
  assert.equal(surviveText(clues), "2 of 3 survive");
  assert.equal(cluesInText({ cluesIn: 2, clueGivers: 4 }), "2 of 4 clues in");
  assert.equal(waitingForGuess(clues, "Jimmy"), 'Jimmy sees "race" and "agile" and gets one guess.');
  assert.match(waitingForGuess(undefined, "Jimmy"), /^No clue survived/);
  assert.equal(removedText("matched"), "Matched, removed");
  assert.equal(removedText(undefined), "Removed");
});

test("every result names the word", () => {
  for (const result of ["correct", "wrong", "passed", "timeout", "away"]) {
    assert.match(resultText({ result, word: "SPRINT", guess: "run" }, "giver", "Jimmy"), /SPRINT/);
  }
  assert.equal(resultText({ result: "correct", word: "OAR" }, "guesser", "Jimmy"), "Correct! You guessed OAR.");
});

test("a sent clue is echoed", () => {
  assert.equal(sentText(undefined), "");
  assert.match(sentText("race"), /^Clue sent: "race"/);
});
