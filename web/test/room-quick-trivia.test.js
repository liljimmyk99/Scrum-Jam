import test from "node:test";
import assert from "node:assert/strict";
import { optionTag, pointsOf, scoresTitle, statusText } from "../js/rooms/quick-trivia-logic.js";

const asking = { number: 3, total: 5, revealed: false, answered: 2, players: 4, yourAnswer: null, standings: [{ id: "a", points: 90 }] };
const shown = { ...asking, revealed: true, yourAnswer: 1, correct: 2, gained: 0 };

test("scores are counted up to the last reveal", () => {
  assert.equal(scoresTitle({ ...asking, number: 1 }), "Scores");
  assert.equal(scoresTitle(asking), "Scores after 2 questions");
  assert.equal(scoresTitle(shown), "Scores after 3 questions");
  assert.equal(pointsOf(asking, "a"), 90);
  assert.equal(pointsOf(asking, "watcher"), 0);
});

test("options are marked in words", () => {
  assert.equal(optionTag(asking, 1), "");
  assert.equal(optionTag({ ...asking, yourAnswer: 1 }, 1), "Locked in");
  assert.equal(optionTag(shown, 1), "Your answer, wrong");
  assert.equal(optionTag(shown, 2), "Correct answer");
  assert.equal(optionTag({ ...shown, yourAnswer: 2 }, 2), "Correct, your answer");
});

test("the status line follows the answer", () => {
  assert.match(statusText(asking, true), /^2 of 4 players have answered\. The answer shows/);
  assert.match(statusText({ ...asking, yourAnswer: 0 }, true), /^Answer locked\./);
  assert.equal(statusText(shown, true), "Not this time. Next question coming up.");
  assert.equal(statusText({ ...shown, yourAnswer: null }, true), "Time ran out. Next question coming up.");
  assert.equal(statusText({ ...shown, gained: 80, number: 5 }, true), "Correct, +80 points. Final scores coming up.");
  assert.equal(statusText(shown, false), "Next question coming up.");
});
