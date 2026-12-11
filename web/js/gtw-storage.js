// Save and restore progress per game and date. No DOM. Takes the storage
// object as an argument so tests can pass fakes; every access is wrapped so
// private mode, quota errors or a missing storage never break the game.
import { MAX_ATTEMPTS, WORD_LENGTH } from "./gtw-state.js";

const VERSION = 1;
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const WORD_RE = /^[A-Z]{5}$/;
const STATES = ["correct", "present", "absent"];

export function storageKey(date) {
  return `scrumjam:guess-the-word:${date}`;
}

/** localStorage if it is usable, else null (it can throw on access). */
export function getStorage() {
  try {
    return window.localStorage || null;
  } catch {
    return null;
  }
}

function validRow(row) {
  return (
    row !== null &&
    typeof row === "object" &&
    typeof row.guess === "string" &&
    WORD_RE.test(row.guess) &&
    Array.isArray(row.result) &&
    row.result.length === WORD_LENGTH &&
    row.result.every((s) => STATES.includes(s))
  );
}

const allCorrect = (row) => row.result.every((s) => s === "correct");

/**
 * Check that parsed data is a plausible game for `date` and return a clean
 * copy, or null. Statuses must agree with the rows (a "won" game's last row is
 * all correct; a "lost" game has all six rows; "playing" has fewer).
 */
export function validateGame(data, date) {
  if (data === null || typeof data !== "object" || Array.isArray(data)) return null;
  if (data.v !== VERSION || data.date !== date) return null;
  if (!Array.isArray(data.rows) || data.rows.length > MAX_ATTEMPTS) return null;
  if (!data.rows.every(validRow)) return null;
  const rows = data.rows.map((r) => ({ guess: r.guess, result: r.result.slice() }));
  const last = rows[rows.length - 1];
  const early = rows.slice(0, -1);
  if (early.some(allCorrect)) return null; // play would have ended already

  if (data.status === "playing") {
    if (rows.length >= MAX_ATTEMPTS || (last && allCorrect(last))) return null;
    return { date, rows, status: "playing", answer: null };
  }
  if (data.status === "won") {
    if (!last || !allCorrect(last)) return null;
    return { date, rows, status: "won", answer: last.guess };
  }
  if (data.status === "lost") {
    if (rows.length !== MAX_ATTEMPTS || allCorrect(last)) return null;
    if (typeof data.answer !== "string" || !WORD_RE.test(data.answer)) return null;
    return { date, rows, status: "lost", answer: data.answer };
  }
  return null;
}

/** The saved game for `date`, or null (nothing saved, corrupt, or storage unusable). */
export function loadGame(storage, date) {
  if (!storage || !DATE_RE.test(String(date))) return null;
  try {
    const raw = storage.getItem(storageKey(date));
    if (raw === null || raw === undefined) return null;
    return validateGame(JSON.parse(raw), date);
  } catch {
    return null;
  }
}

/** Save `game`. Returns true on success, false if it could not be stored. */
export function saveGame(storage, game) {
  if (!storage || !DATE_RE.test(String(game.date))) return false;
  try {
    storage.setItem(
      storageKey(game.date),
      JSON.stringify({ v: VERSION, date: game.date, rows: game.rows, status: game.status, answer: game.answer }),
    );
    return true;
  } catch {
    return false;
  }
}
