// Pure logic for the Mini Crossword. No DOM, no network.
//
// Squares are indexed row * 5 + column. `cells` is the player's grid: 25
// strings, each "" or one letter. `sel` is {cursor, dir}.

export const SIZE = 5;
const BLACK = "#";
const EMPTY = ".";
const ARROWS = { ArrowLeft: ["across", -1], ArrowRight: ["across", 1], ArrowUp: ["down", -1], ArrowDown: ["down", 1] };

export function isOpen(puzzle, i) {
  return i >= 0 && i < SIZE * SIZE && puzzle.rows[Math.floor(i / SIZE)][i % SIZE] !== BLACK;
}

export const other = (dir) => (dir === "across" ? "down" : "across");

export function entryCells(entry, dir) {
  const step = dir === "across" ? 1 : SIZE;
  return Array.from({ length: entry.len }, (_, n) => entry.row * SIZE + entry.col + n * step);
}

/** The entry through square i in that direction, or undefined. */
export function entryAt(puzzle, i, dir) {
  return puzzle[dir].find((e) => entryCells(e, dir).includes(i));
}

/** `dir` if square i has an entry that way, else the other direction. */
function fit(puzzle, i, dir) {
  return entryAt(puzzle, i, dir) ? dir : other(dir);
}

export function firstSelection(puzzle) {
  const e = puzzle.across[0];
  return { cursor: e.row * SIZE + e.col, dir: "across" };
}

/** A click or tap on square i; on the current square it switches direction. */
export function select(puzzle, sel, i) {
  if (!isOpen(puzzle, i)) return sel;
  return { cursor: i, dir: fit(puzzle, i, i === sel.cursor ? other(sel.dir) : sel.dir) };
}

/** A click on a clue: its first empty square, or its first. */
export function selectEntry(cells, entry, dir) {
  const squares = entryCells(entry, dir);
  return { cursor: squares.find((i) => !cells[i]) ?? squares[0], dir };
}

/** The clue after (or before) the current one, across then down. */
export function stepEntry(puzzle, cells, sel, by) {
  const list = [...puzzle.across.map((e) => [e, "across"]), ...puzzle.down.map((e) => [e, "down"])];
  const current = entryAt(puzzle, sel.cursor, sel.dir);
  const at = list.findIndex(([e, dir]) => e === current && dir === sel.dir);
  const [entry, dir] = list[(at + by + list.length) % list.length];
  return selectEntry(cells, entry, dir);
}

/** Arrow keys move to the next open square that way, skipping black ones. */
export function arrow(puzzle, sel, key) {
  const [axis, by] = ARROWS[key];
  let row = Math.floor(sel.cursor / SIZE);
  let col = sel.cursor % SIZE;
  for (;;) {
    if (axis === "across") col += by;
    else row += by;
    if (row < 0 || row >= SIZE || col < 0 || col >= SIZE) return { cursor: sel.cursor, dir: fit(puzzle, sel.cursor, axis) };
    const i = row * SIZE + col;
    if (isOpen(puzzle, i)) return { cursor: i, dir: fit(puzzle, i, axis) };
  }
}

export const isArrow = (key) => Object.hasOwn(ARROWS, key);

/** Put a letter in the current square and step along the entry. */
export function typeLetter(puzzle, cells, sel, letter) {
  const next = [...cells];
  next[sel.cursor] = letter.toUpperCase();
  const squares = entryCells(entryAt(puzzle, sel.cursor, sel.dir), sel.dir);
  const at = squares.indexOf(sel.cursor);
  return { cells: next, sel: { ...sel, cursor: squares[Math.min(at + 1, squares.length - 1)] } };
}

/** Clear the current square, or step back and clear if it is already empty. */
export function backspace(puzzle, cells, sel) {
  const next = [...cells];
  let cursor = sel.cursor;
  if (!next[cursor]) {
    const squares = entryCells(entryAt(puzzle, cursor, sel.dir), sel.dir);
    cursor = squares[Math.max(squares.indexOf(cursor) - 1, 0)];
  }
  next[cursor] = "";
  return { cells: next, sel: { ...sel, cursor } };
}

export const emptyCells = () => Array(SIZE * SIZE).fill("");

/** The grid as the server wants it: "#" black, "." empty. */
export function toRows(puzzle, cells) {
  return puzzle.rows.map((row, r) =>
    [...row].map((ch, c) => (ch === BLACK ? BLACK : cells[r * SIZE + c] || EMPTY)).join(""),
  );
}

export function isFull(puzzle, cells) {
  return cells.every((ch, i) => ch !== "" || !isOpen(puzzle, i));
}

export const sameRows = (a, b) => a !== null && b !== null && a.join() === b.join();

const charAt = (rows, i) => rows[Math.floor(i / SIZE)][i % SIZE];

/** Squares marked wrong that still hold the letter that was checked. */
export function wrongSquares(rows, checked, reply) {
  if (!reply) return new Set();
  return new Set(reply.wrong.filter((i) => charAt(rows, i) === charAt(checked, i)));
}

/** Entry numbers the last check found right and that have not changed since. */
export function struck(puzzle, rows, checked, reply, dir) {
  if (!reply) return new Set();
  const unchanged = (num) => {
    const entry = puzzle[dir].find((e) => e.num === num);
    return entry !== undefined && entryCells(entry, dir).every((i) => charAt(rows, i) === charAt(checked, i));
  };
  return new Set(reply.solved[dir].filter(unchanged));
}

/** The answer grid as cells. */
export function solutionCells(solution) {
  return [...solution.join("")].map((ch) => (ch === BLACK ? "" : ch));
}

export function headline(status, checks) {
  const count = checks === 0 ? "with no checks" : `with ${checks} check${checks === 1 ? "" : "s"}`;
  if (status === "solved") return `Solved ${count}`;
  return checks === 0 ? "Gave up with no checks" : `Gave up after ${checks} check${checks === 1 ? "" : "s"}`;
}

/**
 * Saved data is {cells, checks, checked, reply}: the player's grid, how many
 * checks found the puzzle unfinished, the grid last checked and its reply.
 */
export function validate(data, puzzle) {
  if (!data) return null;
  const { cells, checks, checked, reply } = data;
  if (!Array.isArray(cells) || cells.length !== SIZE * SIZE) return null;
  if (!cells.every((ch, i) => ch === "" || (isOpen(puzzle, i) && /^[A-Z]$/.test(ch)))) return null;
  if (!Number.isInteger(checks) || checks < 0 || checks > 9999) return null;
  if (reply === null && checked === null) return { cells, checks, checked, reply };
  const rowsFit = (rows) =>
    Array.isArray(rows) &&
    rows.length === SIZE &&
    rows.every(
      (row, r) =>
        typeof row === "string" &&
        row.length === SIZE &&
        [...row].every((ch, c) => (puzzle.rows[r][c] === BLACK ? ch === BLACK : /^[A-Z.]$/.test(ch))),
    );
  if (!rowsFit(checked) || !reply || !["playing", "solved", "given_up"].includes(reply.status)) return null;
  if (!Array.isArray(reply.wrong) || !reply.wrong.every((i) => Number.isInteger(i) && isOpen(puzzle, i))) return null;
  if (!reply.solved || !Array.isArray(reply.solved.across) || !Array.isArray(reply.solved.down)) return null;
  if (reply.status !== "playing" && !rowsFit(reply.solution)) return null;
  return { cells, checks, checked, reply };
}
