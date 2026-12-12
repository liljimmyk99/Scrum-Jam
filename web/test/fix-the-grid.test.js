import test from "node:test";
import assert from "node:assert/strict";
import { headline, isHole, shareSquares, shareSummary, step, tileLabel, validate } from "../js/fix-the-grid-logic.js";

const grid = ["ABCDE", "F G H", "IJKLM", "N O P", "QRSTU"];
const marks = ["ggoxg", "g g g", "ggggg", "g g g", "ggggg"];
const puzzle = { grid, marks, swaps: 15, par: 9 };
const reply = { grid, marks, swapsLeft: 14, status: "playing", stars: 0 };

test("gaps and arrow keys", () => {
  assert.deepEqual([6, 8, 16, 18, 7, 0].map(isHole), [true, true, true, true, false, false]);
  assert.equal(step(5, "ArrowRight"), 7);
  assert.equal(step(1, "ArrowDown"), 11);
  assert.equal(step(0, "ArrowLeft"), 0);
});

test("tile labels say the mark", () => {
  assert.equal(tileLabel(grid, marks, 2), "Row 1 column 3, C, belongs in this row or column");
});

test("saved data is validated", () => {
  const data = { swaps: [[0, 1]], reply };
  assert.deepEqual(validate(data, puzzle), data);
  assert.equal(validate({ swaps: [[0, 6]], reply }, puzzle), null);
  assert.equal(validate({ swaps: [[0, 1]], reply: { ...reply, swapsLeft: 3 } }, puzzle), null);
  assert.equal(validate({ swaps: [[0, 1]], reply: { ...reply, status: "won" } }, puzzle), null);
  assert.equal(validate({ swaps: [[0, 1]], reply: { ...reply, grid: ["ZBCDE", ...grid.slice(1)] } }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});

test("share text has squares and stars, no letters", () => {
  const won = { status: "won", swapsLeft: 4, stars: 3 };
  assert.equal(shareSummary(won), "★★★☆☆ · 4 swaps left");
  assert.equal(headline(won), "Fixed with 4 swaps left");
  assert.equal(shareSummary({ status: "lost", swapsLeft: 0, stars: 0 }), "Not solved · 0 swaps left");
  const lines = shareSquares(marks);
  assert.equal(lines[0], "\u{1F7E9}\u{1F7E9}\u{1F7E7}\u{2B1C}\u{1F7E9}");
  assert.equal(lines[1], "\u{1F7E9}\u{2B1B}\u{1F7E9}\u{2B1B}\u{1F7E9}");
});
