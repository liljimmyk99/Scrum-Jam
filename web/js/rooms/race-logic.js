// Pure logic for Race mode (internal/games/race). No DOM, no network.
import { formatDate } from "../archive-logic.js";

/** How many past days the host can pick from, newest first. */
export const MAX_DAYS = 30;

const STATUS = { solved: "Solved", playing: "Playing", failed: "Out of tries" };

/** m:ss.t for a number of milliseconds. */
export function formatMs(ms) {
  const t = Math.max(0, Math.floor(ms / 100));
  const s = Math.floor(t / 10);
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}.${t % 10}`;
}

export const guessesText = (n) => `${n} ${n === 1 ? "guess" : "guesses"}`;

/** The host's starting choices from the game info's setup. */
export function defaultOptions(setup) {
  return { game: setup.games[0]?.slug ?? "", date: "", minutes: setup.defaultMinutes };
}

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

export const minutesLabel = (n) => `${n} minute${n === 1 ? "" : "s"}`;

/** One leaderboard line after the name: "Solved · 1:23.4 · 3 guesses". */
export function standingText(s) {
  const parts = [STATUS[s.status] ?? s.status];
  if (s.status !== "playing") parts.push(formatMs(s.ms ?? 0));
  parts.push(guessesText(s.moves));
  return parts.join(" · ");
}

/** "Guess the Word · Today's puzzle" or "... · Puzzle for Fri, Dec 11, 2026". */
export function puzzleLabel(view) {
  const day = view.today ? "Today's puzzle" : `Puzzle for ${formatDate(view.date, { weekday: true })}`;
  return `${view.title} · ${day}`;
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

/** Each scored row of a tile game: [{text, results}] with the guess text. */
export function tileRows(you) {
  if (!you || !you.reply) return [];
  return you.actions.map((text, i) => ({ text, results: you.reply.results[i] ?? [] }));
}

/** Under the Group the Words board: mistakes left, and whether the last guess was one away. */
export function groupsNote(reply, mistakes) {
  const left = `Mistakes left: ${reply?.mistakesLeft ?? mistakes}`;
  const last = reply?.results?.at(-1);
  return last && last.group < 0 && last.oneAway && reply.status === "playing" ? `One away. ${left}` : left;
}
