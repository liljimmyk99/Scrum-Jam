import test from "node:test";
import assert from "node:assert/strict";
import {
  arrow,
  backspace,
  emptyCells,
  firstSelection,
  headline,
  isFull,
  select,
  selectEntry,
  solutionCells,
  stepEntry,
  struck,
  toRows,
  typeLetter,
  validate,
  wrongSquares,
} from "../js/mini-crossword-logic.js";

const solution = ["#HUSH", "VILLA", "ENTER", "AGREE", "LEAP#"];
const entry = (num, row, col, len) => ({ num, row, col, len, clue: "c" });
const puzzle = {
  rows: ["#....", ".....", ".....", ".....", "....#"],
  across: [entry(1, 0, 1, 4), entry(5, 1, 0, 5), entry(6, 2, 0, 5), entry(7, 3, 0, 5), entry(8, 4, 0, 4)],
  down: [entry(1, 0, 1, 5), entry(2, 0, 2, 5), entry(3, 0, 3, 5), entry(4, 0, 4, 4), entry(5, 1, 0, 4)],
};

test("picking the current square switches direction", () => {
  const start = firstSelection(puzzle);
  assert.deepEqual(start, { cursor: 1, dir: "across" });
  assert.deepEqual(select(puzzle, start, 1), { cursor: 1, dir: "down" });
  assert.deepEqual(select(puzzle, start, 0), start); // black
});

test("typing advances along the entry and stops at its end", () => {
  let state = { cells: emptyCells(), sel: firstSelection(puzzle) };
  for (const letter of "hushx") state = typeLetter(puzzle, state.cells, state.sel, letter);
  assert.equal(toRows(puzzle, state.cells)[0], "#HUSX");
  assert.equal(state.sel.cursor, 4);
});

test("backspace clears, then steps back", () => {
  const cells = emptyCells();
  cells[1] = "H";
  const out = backspace(puzzle, cells, { cursor: 2, dir: "across" });
  assert.equal(out.sel.cursor, 1);
  assert.equal(out.cells[1], "");
});

test("arrows skip black squares, stop at edges and set the direction", () => {
  const sel = { cursor: 5, dir: "across" };
  assert.deepEqual(arrow(puzzle, sel, "ArrowUp"), { cursor: 5, dir: "down" });
  assert.deepEqual(arrow(puzzle, sel, "ArrowDown"), { cursor: 10, dir: "down" });
  assert.deepEqual(arrow(puzzle, { cursor: 1, dir: "down" }, "ArrowLeft"), { cursor: 1, dir: "across" });
});

test("clues pick the first empty square and Enter steps through them", () => {
  const cells = emptyCells();
  cells[5] = "V";
  assert.deepEqual(selectEntry(cells, puzzle.across[1], "across"), { cursor: 6, dir: "across" });
  assert.deepEqual(stepEntry(puzzle, cells, firstSelection(puzzle), -1), { cursor: 10, dir: "down" });
});

test("marks and struck clues last until the letters change", () => {
  const checked = ["#HUSH", "VXL..", ".....", ".....", "....#"];
  const reply = { status: "playing", wrong: [6], solved: { across: [1], down: [] } };
  assert.deepEqual([...wrongSquares(checked, checked, reply)], [6]);
  assert.deepEqual([...struck(puzzle, checked, checked, reply, "across")], [1]);
  const edited = ["#HUS.", "VIL..", ".....", ".....", "....#"];
  assert.equal(wrongSquares(edited, checked, reply).size, 0);
  assert.equal(struck(puzzle, edited, checked, reply, "across").size, 0);
});

test("a full grid and the solution cells", () => {
  assert.equal(isFull(puzzle, solutionCells(solution)), true);
  assert.equal(isFull(puzzle, emptyCells()), false);
});

test("headlines carry no letters from the puzzle", () => {
  assert.equal(headline("solved", 0), "Solved with no checks");
  assert.equal(headline("solved", 1), "Solved with 1 check");
  assert.equal(headline("given_up", 2), "Gave up after 2 checks");
});

test("saved data is validated", () => {
  const data = { cells: emptyCells(), checks: 0, checked: null, reply: null };
  assert.deepEqual(validate(data, puzzle), data);
  const reply = { status: "solved", wrong: [], solved: { across: [], down: [] }, solution };
  const done = { cells: solutionCells(solution), checks: 1, checked: solution, reply };
  assert.deepEqual(validate(done, puzzle), done);
  assert.equal(validate({ ...done, reply: { ...reply, solution: undefined } }, puzzle), null);
  assert.equal(validate({ ...data, cells: ["A", ...data.cells.slice(1)] }, puzzle), null);
  assert.equal(validate({ ...data, checks: -1 }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});
