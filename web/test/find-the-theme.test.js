import test from "node:test";
import assert from "node:assert/strict";
import { adjacent, cleanWord, hintCount, shareMarks, spell, tapCell, validate } from "../js/find-the-theme-logic.js";

const puzzle = {
  grid: ["CATXXX", "XXXDOG", "XXXXXX", "EMUXXX", "XXXXXX", "XXXXXX"],
  lengths: [3, 3, 3],
};
const dog = { index: 1, word: "DOG", path: [9, 10, 11] };
const reply = { found: [dog], hints: [{ index: 0, cell: 0 }], hintsUsed: 1, status: "playing" };

test("neighbors include diagonals and do not wrap", () => {
  assert.equal(adjacent(0, 7), true);
  assert.equal(adjacent(5, 6), false);
  assert.equal(adjacent(3, 3), false);
});

test("tapping extends, takes back, cuts back and starts over", () => {
  assert.deepEqual(tapCell([0], 1), [0, 1]);
  assert.deepEqual(tapCell([0, 1], 1), [0]);
  assert.deepEqual(tapCell([0, 1, 2], 0), [0]);
  assert.deepEqual(tapCell([0, 1], 20), [20]);
  assert.equal(spell(puzzle.grid, [0, 1, 2]), "CAT");
  assert.equal(cleanWord(" c-a t1"), "CAT");
});

test("saved data is validated", () => {
  const data = { actions: ["?", "DOG"], reply };
  assert.deepEqual(validate(data, puzzle), data);
  assert.equal(validate({ actions: ["?", "dog"], reply }, puzzle), null);
  assert.equal(validate({ actions: ["DOG"], reply }, puzzle), null);
  assert.equal(validate({ ...data, reply: { ...reply, found: [{ ...dog, path: [0, 1, 2] }] } }, puzzle), null);
  assert.equal(validate({ ...data, reply: { ...reply, status: "gave_up" } }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});

test("share marks show hinted and missed words without letters", () => {
  const cat = { index: 0, word: "CAT", path: [0, 1, 2] };
  const after = { ...reply, found: [dog, cat] };
  assert.equal(shareMarks(["?", "DOG", "CAT", "!"], after, 3), "\u{1F7E9}\u{1F4A1}⬜");
  assert.equal(hintCount(0), "no hints");
  assert.equal(hintCount(2), "2 hints");
});
