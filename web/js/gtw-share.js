// Share text for a finished game. Pure: no DOM. Emoji squares only, never letters.
import { MAX_ATTEMPTS } from "./gtw-state.js";

const SQUARES = { correct: "\u{1F7E9}", present: "\u{1F7E8}", absent: "⬛" };

/** Headline for the ending panel. */
export function endingHeadline(game) {
  if (game.status === "won") return `Solved in ${game.rows.length} of ${MAX_ATTEMPTS}`;
  return `Out of tries. The word was ${game.answer || "unknown"}`;
}

/** "Scrum Jam · Guess the Word · 4/6" (X/6 when failed), then one line of squares per guess. */
export function shareText(game) {
  const score = game.status === "won" ? String(game.rows.length) : "X";
  const header = `Scrum Jam · Guess the Word · ${score}/${MAX_ATTEMPTS}`;
  const lines = game.rows.map((row) => row.result.map((s) => SQUARES[s] || SQUARES.absent).join(""));
  return [header, ...lines].join("\n");
}
