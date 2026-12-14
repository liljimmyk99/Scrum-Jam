// Pure logic for Race mode (internal/games/race). No DOM, no network. What
// Team vote shares is in daily-logic.js.
import { guessesText } from "./daily-logic.js";

const STATUS = { solved: "Solved", playing: "Playing", failed: "Out of tries" };

/** m:ss.t for a number of milliseconds. */
export function formatMs(ms) {
  const t = Math.max(0, Math.floor(ms / 100));
  const s = Math.floor(t / 10);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}.${t % 10}`;
}

/** The host's starting choices from the game info's setup. */
export function defaultOptions(setup) {
  return { game: setup.games[0]?.slug ?? "", date: "", minutes: setup.defaultMinutes };
}

export const minutesLabel = (n) => `${n} minute${n === 1 ? "" : "s"}`;

/** One leaderboard line after the name: "Solved · 1:23.4 · 3 guesses". */
export function standingText(s) {
  const parts = [STATUS[s.status] ?? s.status];
  if (s.status !== "playing") parts.push(formatMs(s.ms ?? 0));
  parts.push(guessesText(s.moves));
  return parts.join(" · ");
}

/** The line under the board for player `youId`, or a watcher (view.you is unset). */
export function statusLine(view, youId) {
  const you = view.you;
  if (!you) return view.over ? "The race is over." : "You are watching this race.";
  if (you.status === "solved") {
    const ms = view.standings.find((s) => s.id === youId)?.ms ?? 0;
    return `You solved it in ${formatMs(ms)} with ${guessesText(you.actions.length)}.`;
  }
  if (you.status === "failed") return view.over ? "Out of tries." : "Out of tries. Watch the others finish.";
  return view.over ? "Time is up." : "Solve it before the clock runs out.";
}

/** Lines to announce for players who finished since `prev`. */
export function finishNews(prev, next, nameOf) {
  if (!prev) return [];
  const before = new Map(prev.standings.map((s) => [s.id, s.status]));
  return next.standings
    .filter((s) => s.status !== "playing" && before.get(s.id) === "playing")
    .map((s) =>
      s.status === "solved"
        ? `${nameOf(s)} solved it in ${formatMs(s.ms)}.`
        : `${nameOf(s)} is out of tries.`,
    );
}
