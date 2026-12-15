// Landing page logic. Pure: no DOM.
import { shareText } from "./gtw-share.js";
import { MAX_ATTEMPTS, WORD_LENGTH, describeRow } from "./gtw-state.js";

/** The two ways to play, in toggle order. */
export const MODES = [
  { id: "solo", label: "Solve together", tag: "Shared screen" },
  { id: "room", label: "In a room", tag: "Room link" },
];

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
  return games.map((game) => {
    const slug = encodeURIComponent(game.slug);
    return {
      name: game.title,
      blurb: game.blurb || "",
      tag,
      href: modeId === "room" ? `/room.html?game=${slug}` : `/${slug}.html`,
      playLabel: `Play ${game.title}`,
    };
  });
}

const sampleRow = (guess, marks) => ({ guess, result: [...marks].map((k) => STATES[k]) });
const STATES = { a: "absent", p: "present", c: "correct" };

/** A made-up round for the hero before today's game has a guess; never a real answer. */
export const SAMPLE = {
  rows: [sampleRow("CRANE", "aaaaa"), sampleRow("MOIST", "apacc"), sampleRow("GHOST", "ccccc")],
  status: "won",
};

/** True when the hero shows SAMPLE instead of today's saved game. */
export const isSample = (game) => !game?.rows.length;

/**
 * The hero board: MAX_ATTEMPTS rows of WORD_LENGTH {letter, state} from a
 * saved Guess the Word game, or SAMPLE before the first guess.
 */
export function heroRows(game) {
  const shown = isSample(game) ? SAMPLE : game;
  return Array.from({ length: MAX_ATTEMPTS }, (_, r) => {
    const row = shown.rows[r];
    return Array.from({ length: WORD_LENGTH }, (_, c) => ({
      letter: row ? row.guess[c] : "",
      state: row ? row.result[c] : null,
    }));
  });
}

/** Accessible name of the hero board link; says only what is saved. */
export function heroLabel(game) {
  const start = "Today's Guess the Word.";
  if (isSample(game)) return `Example round, solved in ${SAMPLE.rows.length} of ${MAX_ATTEMPTS}. Open today's Guess the Word.`;
  let state = `${game.rows.length} of ${MAX_ATTEMPTS} guesses made.`;
  if (game.status === "won") state = `Solved in ${game.rows.length} of ${MAX_ATTEMPTS}.`;
  if (game.status === "lost") state = "Not solved.";
  const rows = game.rows.map((row, i) => describeRow(i, row)).join(" ");
  return `${start} ${state} ${rows} Open the game.`;
}

/** The made-up result shown under "How a round goes", in the real share format. */
export function exampleResult() {
  const marks = ["aaapa", "apaac", "acccc", "ccccc"];
  return shareText({ status: "won", rows: marks.map((m) => ({ result: [...m].map((k) => STATES[k]) })) });
}
