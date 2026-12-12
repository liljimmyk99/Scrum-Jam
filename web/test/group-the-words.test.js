import test from "node:test";
import assert from "node:assert/strict";
import { alreadyGuessed, headline, remaining, shareSquares, shuffle, toggle, validate } from "../js/group-the-words-logic.js";

const groups = ["A", "B", "C", "D"].map((p, index) => ({ index, name: p, words: [1, 2, 3, 4].map((n) => p + n) }));
const puzzle = { words: groups.flatMap((g) => g.words), mistakes: 4 };
const playing = { results: [{ group: 0 }], solved: [groups[0]], mistakesLeft: 4, status: "playing" };

test("selection is capped at four and toggles off", () => {
  assert.deepEqual(toggle(["A1"], "A1"), []);
  assert.deepEqual(toggle(["A1", "A2", "A3", "A4"], "B1"), ["A1", "A2", "A3", "A4"]);
});

test("shuffle keeps every word and remaining drops found ones", () => {
  assert.deepEqual(shuffle(puzzle.words, Math.random).sort(), [...puzzle.words].sort());
  assert.equal(remaining(puzzle.words, playing).length, 12);
});

test("a repeated guess is spotted in any order", () => {
  assert.equal(alreadyGuessed([["A1", "B1", "C1", "D1"]], ["D1", "C1", "B1", "A1"]), true);
});

test("saved data is validated", () => {
  const data = { guesses: [groups[0].words], reply: playing };
  assert.deepEqual(validate(data, puzzle), data);
  assert.equal(validate({ guesses: [["X", "Y", "Z", "W"]], reply: playing }, puzzle), null);
  assert.equal(validate({ guesses: [groups[0].words], reply: { ...playing, status: "won" } }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});

test("share squares are colors only", () => {
  assert.deepEqual(shareSquares([["A1", "B1", "C1", "D1"]], groups), ["\u{1F7E6}\u{1F7E9}\u{1F7E7}\u{1F7EA}"]);
  assert.equal(headline({ status: "won", mistakesLeft: 3 }), "Solved with 1 mistake");
});
