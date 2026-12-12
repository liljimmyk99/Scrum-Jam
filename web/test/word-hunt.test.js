import test from "node:test";
import assert from "node:assert/strict";
import {
  EMPTY,
  adjacent,
  deleteLetter,
  findPath,
  headline,
  localProblem,
  shareLines,
  tapCell,
  typeLetter,
  validate,
} from "../js/word-hunt-logic.js";

const letters = "STANPRIDLANEKEYS";
const puzzle = { grid: ["STAN", "PRID", "LANE", "KEYS"], minLength: 4 };
const type = (word) => [...word].reduce((e, l) => typeLetter(letters, e, l), EMPTY);

test("paths use touching tiles once, without wrapping", () => {
  assert.equal(adjacent(3, 4), false);
  assert.equal(adjacent(0, 5), true);
  assert.deepEqual(findPath(letters, "KEYS"), [12, 13, 14, 15]);
  assert.equal(findPath(letters, "SS"), null);
  assert.equal(findPath(letters, "STANDS"), null);
});

test("typing follows a path and can backtrack to another", () => {
  assert.equal(type("TRAIN").path.length, 5);
  assert.equal(type("SA").path, null);
  assert.deepEqual(deleteLetter(letters, type("SA")), { word: "S", path: [0] });
  assert.deepEqual(deleteLetter(letters, type("S")), EMPTY);
});

test("tapping extends, takes back and restarts", () => {
  let e = tapCell(letters, EMPTY, 0);
  e = tapCell(letters, e, 1);
  assert.deepEqual(e, { word: "ST", path: [0, 1] });
  assert.deepEqual(tapCell(letters, e, 1), { word: "S", path: [0] });
  assert.deepEqual(tapCell(letters, e, 15), { word: "S", path: [15] });
  assert.deepEqual(tapCell(letters, type("SA"), 1), { word: "T", path: [1] });
});

test("words that cannot count are not sent", () => {
  assert.match(localProblem("SEA", [], [], 4), /4 letters/);
  assert.match(localProblem("SASS", null, [], 4), /not on the grid/);
  assert.match(localProblem("KEYS", [1], [{ word: "KEYS" }], 4), /already/);
  assert.equal(localProblem("KEYS", [1], [], 4), "");
});

const result = {
  status: "finished",
  words: 1,
  points: 4,
  percent: 12,
  commonWords: 30,
  commonFound: 1,
  commonPoints: 150,
  missed: ["TRAIN"],
};

test("share text has counts and no words", () => {
  const text = [headline(result), ...shareLines(result)].join("\n");
  assert.equal(headline(result), "1 word · 4 points");
  assert.ok(!text.includes("TRAIN"));
});

test("saved data is validated", () => {
  const data = { found: [{ word: "KEYS", points: 4, bonus: false }], result: null };
  assert.deepEqual(validate(data, puzzle), data);
  assert.deepEqual(validate({ ...data, result }, puzzle), { ...data, result });
  assert.equal(validate({ found: [...data.found, ...data.found], result: null }, puzzle), null);
  assert.equal(validate({ found: [{ word: "ZEBRA", points: 5, bonus: false }], result: null }, puzzle), null);
  assert.equal(validate({ found: [], result: { status: "finished" } }, puzzle), null);
  assert.equal(validate({ found: [] }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});
