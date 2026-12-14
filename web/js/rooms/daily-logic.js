// Pure logic shared by the daily game room modes, Race and Team vote
// (internal/games/daily). No DOM, no network.
import { formatDate } from "../archive-logic.js";
import { display } from "../guess-the-equation-logic.js";

/** How many past days the host can pick from, newest first. */
export const MAX_DAYS = 30;

export const guessesText = (n) => `${n} ${n === 1 ? "guess" : "guesses"}`;

/**
 * The days the host can pick for a game: "" (today) first, then the
 * archive's past days for it (already newest first), at most MAX_DAYS.
 */
export function dayChoices(archive, slug) {
  const days = [{ value: "", label: "Today" }];
  const game = archive?.games?.find((g) => g.slug === slug);
  for (const date of (game?.dates ?? []).slice(0, MAX_DAYS)) {
    days.push({ value: date, label: formatDate(date, { weekday: true }) });
  }
  return days;
}

/** "Guess the Word · Today's puzzle" or "... · Puzzle for Fri, Dec 11, 2026". */
export function puzzleLabel(view) {
  const day = view.today ? "Today's puzzle" : `Puzzle for ${formatDate(view.date, { weekday: true })}`;
  return `${view.title} · ${day}`;
}

/**
 * A typed guess as the server takes it: Guess the Word wants five letters
 * A-Z; Guess the Equation wants 0-9 + - * / =, with × and ÷ accepted.
 * Returns null when it cannot be one.
 */
export function cleanGuess(game, text) {
  const t = String(text).replace(/\s+/g, "");
  if (game === "guess-the-word") {
    const word = t.toUpperCase();
    return /^[A-Z]{5}$/.test(word) ? word : null;
  }
  if (game === "guess-the-equation") {
    const eq = t.replace(/×/g, "*").replace(/÷/g, "/").replace(/x/gi, "*");
    return /^[0-9+\-*/=]{8}$/.test(eq) ? eq : null;
  }
  return null;
}

/** An action (a guess, or a list of words) as text to show. */
export function actionText(game, action) {
  if (Array.isArray(action)) return action.join(", ");
  if (typeof action !== "string") return "";
  return game === "guess-the-equation" ? display(action) : action;
}

/** Each scored row of a tile game: [{text, results}] with the guess text. */
export function tileRows(state) {
  if (!state || !state.reply) return [];
  return state.actions.map((text, i) => ({ text, results: state.reply.results[i] ?? [] }));
}

/** Under the Group the Words board: mistakes left, and whether the last guess was one away. */
export function groupsNote(reply, mistakes) {
  const left = `Mistakes left: ${reply?.mistakesLeft ?? mistakes}`;
  const last = reply?.results?.at(-1);
  return last && last.group < 0 && last.oneAway && reply.status === "playing" ? `One away. ${left}` : left;
}
