// Pure logic for Word Hunt. No DOM, no network. Cells are numbered 0..15, row
// by row; `letters` is the grid as one 16-letter string.

export const SIZE = 4;

export function adjacent(a, b) {
  const rows = Math.abs(Math.floor(a / SIZE) - Math.floor(b / SIZE));
  const cols = Math.abs((a % SIZE) - (b % SIZE));
  return a !== b && rows <= 1 && cols <= 1;
}

/** The cells of a path spelling `word` with each tile once, or null. */
export function findPath(letters, word) {
  if (!word || word.length > letters.length) return null;
  const path = [];
  const walk = (cell) => {
    if (letters[cell] !== word[path.length] || path.includes(cell)) return false;
    if (path.length > 0 && !adjacent(path[path.length - 1], cell)) return false;
    path.push(cell);
    if (path.length === word.length) return true;
    for (let next = 0; next < letters.length; next++) if (walk(next)) return true;
    path.pop();
    return false;
  };
  for (let cell = 0; cell < letters.length; cell++) if (walk(cell)) return path;
  return null;
}

// The word being built is {word, path}; path is null when the typed letters are
// not on the grid.
export const EMPTY = Object.freeze({ word: "", path: Object.freeze([]) });

/** Add a typed letter, keeping the current path if it can simply grow. */
export function typeLetter(letters, entry, letter) {
  if (entry.word.length >= letters.length) return entry;
  const word = entry.word + letter;
  if (entry.path) {
    const last = entry.path[entry.path.length - 1];
    for (let cell = 0; cell < letters.length; cell++) {
      const free = !entry.path.includes(cell) && (last === undefined || adjacent(last, cell));
      if (free && letters[cell] === letter) return { word, path: [...entry.path, cell] };
    }
  }
  return { word, path: findPath(letters, word) };
}

export function deleteLetter(letters, entry) {
  const word = entry.word.slice(0, -1);
  if (!word) return EMPTY;
  return { word, path: entry.path ? entry.path.slice(0, -1) : findPath(letters, word) };
}

/**
 * A tapped tile extends the path; tapping the last tile takes it back; a tile
 * that cannot continue the path starts a new one there.
 */
export function tapCell(letters, entry, cell) {
  const path = entry.path || [];
  const last = path[path.length - 1];
  if (cell === last) return deleteLetter(letters, entry);
  if (entry.path && !path.includes(cell) && (last === undefined || adjacent(last, cell))) {
    return { word: entry.word + letters[cell], path: [...path, cell] };
  }
  return { word: letters[cell], path: [cell] };
}

/** Why a word need not be sent to the server, or "". */
export function localProblem(word, path, found, minLength) {
  if (word.length < minLength) return `Words need ${minLength} letters or more.`;
  if (!path) return `${word} is not on the grid.`;
  if (found.some((f) => f.word === word)) return `You already found ${word}.`;
  return "";
}

export function totalPoints(found) {
  return found.reduce((sum, f) => sum + f.points, 0);
}

export const plural = (n, noun) => `${n} ${noun}${n === 1 ? "" : "s"}`;

export function headline(result) {
  return `${plural(result.words, "word")} · ${plural(result.points, "point")}`;
}

/** The share lines: counts only, never a word. */
export function shareLines(result) {
  return [
    `${result.percent}% of the common-word points`,
    `${result.commonFound} of ${result.commonWords} common words`,
  ];
}

const count = (n) => Number.isInteger(n) && n >= 0;

/** Saved data is {found, result}; check it fits today's grid. */
export function validate(data, puzzle) {
  if (!data || !Array.isArray(data.found)) return null;
  const letters = puzzle.grid.join("");
  const seen = new Set();
  for (const f of data.found) {
    if (!f || typeof f.word !== "string" || f.word.length < puzzle.minLength) return null;
    if (seen.has(f.word) || f.points !== f.word.length || typeof f.bonus !== "boolean") return null;
    if (!findPath(letters, f.word)) return null;
    seen.add(f.word);
  }
  const r = data.result;
  if (r !== null) {
    if (!r || r.status !== "finished") return null;
    if (![r.words, r.points, r.percent, r.commonWords, r.commonFound, r.commonPoints].every(count)) return null;
    if (!Array.isArray(r.missed) || !r.missed.every((w) => typeof w === "string")) return null;
  }
  return { found: data.found, result: r };
}
