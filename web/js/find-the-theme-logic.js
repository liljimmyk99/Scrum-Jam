// Pure logic for Find the Theme. No DOM, no network.

export const SIZE = 6;
export const HINT = "?";
export const GIVE_UP = "!";
const WORD_RE = /^[A-Z]{3,12}$/;
const STATUSES = ["playing", "won", "gave_up"];

/** Whether two cells touch, diagonals included. */
export function adjacent(a, b) {
  const rows = Math.abs(Math.floor(a / SIZE) - Math.floor(b / SIZE));
  const cols = Math.abs((a % SIZE) - (b % SIZE));
  return a !== b && rows <= 1 && cols <= 1;
}

/**
 * The traced cells after tapping `cell`: a neighbor of the last one extends the
 * trace, the last one again takes it back, a traced cell cuts back to it and
 * any other cell starts over there.
 */
export function tapCell(picked, cell) {
  const at = picked.indexOf(cell);
  if (at >= 0) return picked.slice(0, at === picked.length - 1 ? at : at + 1);
  if (picked.length && adjacent(picked[picked.length - 1], cell)) return [...picked, cell];
  return [cell];
}

export function spell(grid, cells) {
  return cells.map((c) => grid[Math.floor(c / SIZE)][c % SIZE]).join("");
}

/** What was typed, as the server wants it: capital letters only. */
export function cleanWord(text) {
  return String(text).toUpperCase().replace(/[^A-Z]/g, "");
}

export function isWord(word) {
  return WORD_RE.test(word);
}

export function position(cell) {
  return `row ${Math.floor(cell / SIZE) + 1} column ${(cell % SIZE) + 1}`;
}

/** Saved data is {actions, reply}; check it fits today's puzzle. */
export function validate(data, puzzle) {
  if (!data || !Array.isArray(data.actions) || data.actions.length === 0) return null;
  const okAction = (a) => a === HINT || a === GIVE_UP || (typeof a === "string" && WORD_RE.test(a));
  if (data.actions.length > 2 * puzzle.lengths.length + 1 || !data.actions.every(okAction)) return null;
  const r = data.reply;
  if (!r || !STATUSES.includes(r.status) || !Array.isArray(r.found) || !Array.isArray(r.hints)) return null;
  const okIndex = (i) => Number.isInteger(i) && i >= 0 && i < puzzle.lengths.length;
  const okCell = (c) => Number.isInteger(c) && c >= 0 && c < SIZE * SIZE;
  const okWord = (w) =>
    w && okIndex(w.index) && Array.isArray(w.path) && w.path.every(okCell) &&
    w.path.length === puzzle.lengths[w.index] && spell(puzzle.grid, w.path) === w.word;
  if (!r.found.every(okWord)) return null;
  if (!r.hints.every((h) => h && okIndex(h.index) && okCell(h.cell))) return null;
  if (!Number.isInteger(r.hintsUsed) || r.hintsUsed !== data.actions.filter((a) => a === HINT).length) return null;
  if (r.status === "gave_up" && !(Array.isArray(r.revealed) && r.revealed.every(okWord))) return null;
  return { actions: data.actions, reply: r };
}

export function headline(reply, total) {
  return `Found ${reply.found.length} of ${total} words`;
}

export function hintCount(n) {
  return n === 0 ? "no hints" : `${n} hint${n === 1 ? "" : "s"}`;
}

/**
 * One mark per word, in the order found and then the rest: green square found,
 * light bulb found after its hint, white square not found. No letters.
 */
export function shareMarks(actions, reply, total) {
  // The server hints the first word, in puzzle order, not yet found or hinted.
  const found = new Set();
  const hinted = new Set();
  const byWord = new Map(reply.found.map((w) => [w.word, w.index]));
  for (const action of actions) {
    if (action === HINT) {
      let i = 0;
      while (found.has(i) || hinted.has(i)) i++;
      hinted.add(i);
    } else if (byWord.has(action)) {
      found.add(byWord.get(action));
    }
  }
  const marks = reply.found.map((w) => (hinted.has(w.index) ? "\u{1F4A1}" : "\u{1F7E9}"));
  return marks.join("") + "⬜".repeat(total - marks.length);
}
