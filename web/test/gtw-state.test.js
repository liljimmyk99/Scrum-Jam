import test from "node:test";
import assert from "node:assert/strict";
import {
  applyGuess,
  backspace,
  describeRow,
  errorMessage,
  formatElapsed,
  isOver,
  keyName,
  keyStates,
  newGame,
  nextAttempt,
  typeLetter,
} from "../js/gtw-state.js";

const reply = (result, solved = false, answer) => ({ result, solved, answer });
const A = "absent";
const P = "present";
const C = "correct";

test("newGame starts empty and playing", () => {
  const g = newGame("2026-12-11");
  assert.equal(g.status, "playing");
  assert.equal(nextAttempt(g), 1);
  assert.equal(isOver(g), false);
});

test("applyGuess is immutable and increments the attempt", () => {
  const g = newGame("d");
  const g2 = applyGuess(g, "CRANE", reply([A, A, P, A, C]));
  assert.equal(g.rows.length, 0);
  assert.equal(g2.rows.length, 1);
  assert.equal(nextAttempt(g2), 2);
  assert.equal(g2.status, "playing");
  assert.equal(g2.answer, null);
});

test("solving ends the game with the answer", () => {
  const g = applyGuess(newGame("d"), "EAGLE", reply([C, C, C, C, C], true, "EAGLE"));
  assert.equal(g.status, "won");
  assert.equal(g.answer, "EAGLE");
  assert.equal(isOver(g), true);
});

test("sixth miss loses and keeps the answer", () => {
  let g = newGame("d");
  for (let i = 0; i < 5; i++) g = applyGuess(g, "CRANE", reply([A, A, A, A, A]));
  assert.equal(g.status, "playing");
  g = applyGuess(g, "CRANE", reply([A, A, A, A, A], false, "MERGE"));
  assert.equal(g.status, "lost");
  assert.equal(g.answer, "MERGE");
});

test("keyStates keeps the best state: correct > present > absent", () => {
  let g = newGame("d");
  g = applyGuess(g, "ABBEY", reply([A, P, A, C, A]));
  g = applyGuess(g, "BOBBY", reply([C, A, P, A, A]));
  const k = keyStates(g);
  assert.equal(k.B, C); // present, then correct, then present again: stays correct
  assert.equal(k.A, A);
  assert.equal(k.E, C);
  assert.equal(k.O, A);
  assert.equal(k.Z, undefined);
});

test("typeLetter upper-cases, caps at 5, ignores non-letters", () => {
  let cur = "";
  for (const ch of "crane!") cur = typeLetter(cur, ch);
  assert.equal(cur, "CRANE");
  assert.equal(typeLetter("CRANE", "x"), "CRANE");
  assert.equal(typeLetter("", "1"), "");
  assert.equal(typeLetter("", "ab"), "");
  assert.equal(backspace("CRANE"), "CRAN");
  assert.equal(backspace(""), "");
});

test("errorMessage maps codes and falls back", () => {
  assert.match(errorMessage("not_in_word_list"), /word list/);
  assert.match(errorMessage("anything_else"), /wrong/);
});

test("describeRow and formatElapsed", () => {
  assert.equal(describeRow(1, { guess: "AB", result: [A, C] }), "Guess 2: A absent, B correct.");
  assert.equal(formatElapsed(0), "0:00");
  assert.equal(formatElapsed(75.9), "1:15");
  assert.equal(formatElapsed(-3), "0:00");
});

test("keyName says what is known about a letter", () => {
  assert.equal(keyName("Q", undefined), "Q");
  assert.equal(keyName("Q", "absent"), "Q, absent");
});
