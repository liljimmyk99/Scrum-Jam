// Pure board and keyboard logic for Guess the Word. No DOM, no network.

export const WORD_LENGTH = 5;
export const MAX_ATTEMPTS = 6;

const RANK = { absent: 1, present: 2, correct: 3 };

/** A fresh game for a date. */
export function newGame(date) {
  return { date, rows: [], status: "playing", answer: null };
}

/** The attempt number the next guess will be (guesses so far + 1). */
export function nextAttempt(game) {
  return game.rows.length + 1;
}

export function isOver(game) {
  return game.status !== "playing";
}

/**
 * Record a scored guess. `reply` is the API response
 * {result, solved, answer?}. Returns a new game; the input is untouched.
 */
export function applyGuess(game, guess, reply) {
  const rows = game.rows.concat([{ guess, result: reply.result.slice() }]);
  let status = "playing";
  if (reply.solved) status = "won";
  else if (rows.length >= MAX_ATTEMPTS) status = "lost";
  return {
    date: game.date,
    rows,
    status,
    answer: status === "playing" ? null : reply.answer || null,
  };
}

/** Best state seen for each letter: correct > present > absent. */
export function keyStates(game) {
  const best = {};
  for (const row of game.rows) {
    for (let i = 0; i < row.guess.length; i++) {
      const letter = row.guess[i];
      const state = row.result[i];
      if (!best[letter] || RANK[state] > RANK[best[letter]]) best[letter] = state;
    }
  }
  return best;
}

export function isLetter(ch) {
  return typeof ch === "string" && /^[A-Za-z]$/.test(ch);
}

/** Append a letter to the row being typed (upper-cased, capped at 5). */
export function typeLetter(current, ch) {
  if (!isLetter(ch) || current.length >= WORD_LENGTH) return current;
  return current + ch.toUpperCase();
}

export function backspace(current) {
  return current.slice(0, -1);
}

/** Map an API error code to a message for the player. */
export function errorMessage(code) {
  switch (code) {
    case "invalid_guess":
      return "Enter a five-letter word.";
    case "not_in_word_list":
      return "Not in the word list.";
    case "invalid_attempt":
      return "This page is out of sync. Reload and try again.";
    case "not_found":
      return "There is no puzzle for today yet.";
    case "rate_limited":
      return "Too many tries. Wait a moment and try again.";
    default:
      return "Something went wrong. Try again.";
  }
}

/** Screen reader summary of a scored guess, e.g. "Guess 2: C absent, ...". */
export function describeRow(index, row) {
  const parts = [];
  for (let i = 0; i < row.guess.length; i++) parts.push(`${row.guess[i]} ${row.result[i]}`);
  return `Guess ${index + 1}: ${parts.join(", ")}.`;
}

export { formatElapsed } from "./shared/format.js";

/** A keyboard key's accessible name: the letter and what is known about it. */
export function keyName(letter, state) {
  return state ? `${letter}, ${state}` : letter;
}
