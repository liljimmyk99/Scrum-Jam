// Pure logic for Fix the Grid. No DOM, no network.

export const SIDE = 5;
export const CELLS = SIDE * SIDE;
const GREEN = "\u{1F7E9}";
const ORANGE = "\u{1F7E7}";
const GREY = "\u{2B1C}";
const GAP = "\u{2B1B}";

const MARKS = {
  g: { tile: "tile-correct", text: "in the right place" },
  o: { tile: "tile-present", text: "belongs in this row or column" },
  x: { tile: "tile-absent", text: "belongs somewhere else" },
};

/** The four gaps. */
export function isHole(i) {
  return Math.floor(i / SIDE) % 2 === 1 && (i % SIDE) % 2 === 1;
}

/** The letter or mark of cell i in a list of five row strings. */
export function at(rows, i) {
  return rows[Math.floor(i / SIDE)][i % SIDE];
}

export function tileClass(mark) {
  return MARKS[mark].tile;
}

/** What a screen reader says for a tile. */
export function tileLabel(grid, marks, i) {
  return `Row ${Math.floor(i / SIDE) + 1} column ${(i % SIDE) + 1}, ${at(grid, i)}, ${MARKS[at(marks, i)].text}`;
}

/** The next tile from i in an arrow key's direction, or i at the edge. */
export function step(i, key) {
  const move = { ArrowLeft: [0, -1], ArrowRight: [0, 1], ArrowUp: [-1, 0], ArrowDown: [1, 0] }[key];
  if (!move) return i;
  let row = Math.floor(i / SIDE);
  let col = i % SIDE;
  for (;;) {
    row += move[0];
    col += move[1];
    if (row < 0 || row >= SIDE || col < 0 || col >= SIDE) return i;
    if (!isHole(row * SIDE + col)) return row * SIDE + col;
  }
}

const plural = (n) => `${n} swap${n === 1 ? "" : "s"}`;

export function headline(reply) {
  return reply.status === "won" ? `Fixed with ${plural(reply.swapsLeft)} left` : "Out of swaps";
}

export function shareSummary(reply) {
  const stars = "\u{2605}".repeat(reply.stars) + "\u{2606}".repeat(5 - reply.stars);
  const result = reply.status === "won" ? stars : "Not solved";
  return `${result} · ${plural(reply.swapsLeft)} left`;
}

/** The final grid as colored squares, no letters. */
export function shareSquares(marks) {
  const square = { g: GREEN, o: ORANGE, x: GREY, " ": GAP };
  return marks.map((row) => [...row].map((m) => square[m]).join(""));
}

function rowsOf(rows, pattern) {
  return (
    Array.isArray(rows) &&
    rows.length === SIDE &&
    rows.every((row, r) => typeof row === "string" && row.length === SIDE && [...row].every((ch, c) => (isHole(r * SIDE + c) ? ch === " " : pattern.test(ch))))
  );
}

/** Saved data is {swaps, reply}; check it fits today's grid. */
export function validate(data, puzzle) {
  if (!data || !Array.isArray(data.swaps) || data.swaps.length === 0 || data.swaps.length > puzzle.swaps) return null;
  const tile = (i) => Number.isInteger(i) && i >= 0 && i < CELLS && !isHole(i);
  if (!data.swaps.every((s) => Array.isArray(s) && s.length === 2 && s.every(tile))) return null;
  const r = data.reply;
  if (!r || !rowsOf(r.grid, /^[A-Z]$/) || !rowsOf(r.marks, /^[gox]$/)) return null;
  if (r.swapsLeft !== puzzle.swaps - data.swaps.length) return null;
  if (!["playing", "won", "lost"].includes(r.status)) return null;
  if (!Number.isInteger(r.stars) || r.stars < 0 || r.stars > 5) return null;
  if (r.status !== "playing" && !rowsOf(r.solution, /^[A-Z]$/)) return null;
  // The same letters as today's scramble.
  const letters = (grid) => [...grid.join("")].sort().join("");
  if (letters(r.grid) !== letters(puzzle.grid)) return null;
  return { swaps: data.swaps, reply: r };
}
