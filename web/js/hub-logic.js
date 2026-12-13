// Landing page logic. Pure: no DOM.
import { shareText } from "./gtw-share.js";
import { MAX_ATTEMPTS, WORD_LENGTH, describeRow } from "./gtw-state.js";

/** The two ways to play, in toggle order. */
export const MODES = [
  { id: "solo", label: "Solve together", tag: "Shared screen" },
  { id: "room", label: "In a room", tag: "Room link" },
];

const COLORS = ["blue", "green", "orange", "purple"];

/** Card accent for the card at `index` within its tab. */
export function cardColor(index) {
  return COLORS[index % COLORS.length];
}

/** "Solve together · 10"; just the label while the count is unknown (null). */
export function tabLabel(modeId, count) {
  const { label } = MODES.find((m) => m.id === modeId);
  return Number.isInteger(count) ? `${label} · ${count}` : label;
}

/** "1 game", "10 games"; empty while unknown. */
export function countText(count) {
  if (!Number.isInteger(count)) return "";
  return count === 1 ? "1 game" : `${count} games`;
}

/** The hero's second link; `counts` is {solo, room}, null for a list not loaded. */
export function browseText(counts) {
  const { solo, room } = counts;
  if (!Number.isInteger(solo) || !Number.isInteger(room)) return "Browse all games";
  return `Browse all ${countText(solo + room)}`;
}

/** What each game card shows, for one tab's list from the API. */
export function cards(games, modeId) {
  const { tag } = MODES.find((m) => m.id === modeId);
  return games.map((game, index) => {
    const slug = encodeURIComponent(game.slug);
    return {
      name: game.title,
      blurb: game.blurb || "",
      tag,
      color: cardColor(index),
      href: modeId === "room" ? `/room.html?game=${slug}` : `/${slug}.html`,
      playLabel: `Play ${game.title}`,
    };
  });
}

/**
 * The hero board: MAX_ATTEMPTS rows of WORD_LENGTH {letter, state} from a
 * saved Guess the Word game (null before playing).
 */
export function heroRows(game) {
  return Array.from({ length: MAX_ATTEMPTS }, (_, r) => {
    const row = game?.rows[r];
    return Array.from({ length: WORD_LENGTH }, (_, c) => ({
      letter: row ? row.guess[c] : "",
      state: row ? row.result[c] : null,
    }));
  });
}

/** Accessible name of the hero board link; says only what is saved. */
export function heroLabel(game) {
  const start = "Today's Guess the Word.";
  if (!game || game.rows.length === 0) return `${start} Empty board, no guesses yet. Open the game.`;
  let state = `${game.rows.length} of ${MAX_ATTEMPTS} guesses made.`;
  if (game.status === "won") state = `Solved in ${game.rows.length} of ${MAX_ATTEMPTS}.`;
  if (game.status === "lost") state = "Not solved.";
  const rows = game.rows.map((row, i) => describeRow(i, row)).join(" ");
  return `${start} ${state} ${rows} Open the game.`;
}

/** The made-up result shown under "How a round goes", in the real share format. */
export function exampleResult() {
  const marks = ["aaapa", "apaac", "acccc", "ccccc"];
  const states = { a: "absent", p: "present", c: "correct" };
  return shareText({ status: "won", rows: marks.map((m) => ({ result: [...m].map((k) => states[k]) })) });
}
