// Pure logic for Guess the Equation. No DOM, no network. Guesses use * and /
// on the wire; × and ÷ are only how they are shown.

export const LENGTH = 8;
export const TRIES = 6;

const SYMBOLS = { "*": "×", "/": "÷" };
const NAMES = { "+": "plus", "-": "minus", "*": "times", "/": "divided by", "=": "equals" };
const SQUARES = { correct: "\u{1F7E9}", present: "\u{1F7E7}", absent: "⬛" };
const RANK = { absent: 1, present: 2, correct: 3 };
const GUESS_RE = /^[0-9+\-*/=]{8}$/;

export const symbol = (ch) => SYMBOLS[ch] || ch;
export const spoken = (ch) => NAMES[ch] || ch;
export const display = (text) => [...text].map(symbol).join("");

/** The character a key stands for (physical or on screen), or null. */
export function charFor(key) {
  if (key === "×") return "*";
  if (key === "÷") return "/";
  return /^[0-9+\-*/=]$/.test(key) ? key : null;
}

export function typeChar(current, ch) {
  return current.length < LENGTH ? current + ch : current;
}

export const erase = (current) => current.slice(0, -1);

/** The best state each character has reached. */
export function keyStates(guesses, results) {
  const best = {};
  guesses.forEach((guess, r) => {
    [...guess].forEach((ch, i) => {
      const state = results[r][i];
      if (!best[ch] || RANK[state] > RANK[best[ch]]) best[ch] = state;
    });
  });
  return best;
}

export function describeRow(index, guess, result) {
  const parts = [...guess].map((ch, i) => `${spoken(ch)} ${result[i]}`);
  return `Guess ${index + 1}: ${parts.join(", ")}.`;
}

export function headline(guesses, reply) {
  return reply.status === "won" ? `Solved in ${guesses.length} of ${TRIES}` : "Out of tries";
}

export const score = (guesses, reply) => `${reply.status === "won" ? guesses.length : "X"}/${TRIES}`;

/** One line of squares per guess; never the characters. */
export function shareSquares(results) {
  return results.map((row) => row.map((s) => SQUARES[s] || SQUARES.absent).join(""));
}

/** Saved data is {guesses, reply}; returns a clean copy or null. */
export function validate(data) {
  if (!data || !Array.isArray(data.guesses)) return null;
  const { guesses, reply } = data;
  const isGuess = (g) => typeof g === "string" && GUESS_RE.test(g);
  if (guesses.length === 0 || guesses.length > TRIES || !guesses.every(isGuess)) return null;
  if (!reply || !["playing", "won", "lost"].includes(reply.status)) return null;
  const isRow = (r) => Array.isArray(r) && r.length === LENGTH && r.every((s) => Object.hasOwn(RANK, s));
  if (!Array.isArray(reply.results) || reply.results.length !== guesses.length) return null;
  if (!reply.results.every(isRow)) return null;
  if (reply.status !== "playing" && !isGuess(reply.answer)) return null;
  return { guesses, reply };
}
