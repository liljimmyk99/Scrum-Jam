// Team history and streaks: what the numbers in a result mean, and the text
// shown for them. Pure: no DOM. The server keeps the first result per game and
// day; only plays on the puzzle's own day count toward streaks.

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const SLUG_RE = /^[a-z0-9-]{1,40}$/;
export const MAX_SCORE = 99999;

/**
 * What each daily game sends as its score, as a noun for the history page.
 * Games not listed still record; their score shows as a bare number.
 */
export const SCORE_UNITS = {
  "guess-the-word": "guess",
  "group-the-words": "mistake",
  "crack-the-brackets": "wrong answer",
  "find-the-theme": "hint",
  "fix-the-grid": "swap left",
  "four-at-once": "guess",
  "guess-by-meaning": "guess",
  "guess-the-equation": "guess",
  "mini-crossword": "check",
  "word-hunt": "point",
};

const plural = (n, noun) => {
  if (n === 1) return `1 ${noun}`;
  if (noun === "swap left") return `${n} swaps left`;
  if (noun === "wrong answer") return `${n} wrong answers`;
  return `${n} ${noun.endsWith("s") ? `${noun}es` : `${noun}s`}`;
};

/** A clean {solved, score} for the API, or null if it is not one. */
export function cleanResult(result) {
  if (!result || typeof result.solved !== "boolean") return null;
  const { score } = result;
  if (!Number.isInteger(score) || score < 0 || score > MAX_SCORE) return null;
  return { solved: result.solved, score };
}

/** "Solved 12 days running", or "" for no streak. */
export function streakText(n) {
  if (!Number.isInteger(n) || n < 1) return "";
  return n === 1 ? "Solved 1 day running" : `Solved ${n} days running`;
}

/** The hub's line for a history API reply, or null to hide it (history off). */
export function hubStreakText(body) {
  if (!body || body.enabled !== true) return null;
  const n = body.streaks ? body.streaks.team : 0;
  return streakText(n) || "No streak yet. Solve today's puzzle to start one.";
}

/**
 * The end panel line after a result is recorded: the game's own streak and
 * the team's (any game). `reply` is the result API reply; "" if nothing to say.
 */
export function endingStreakText(reply, game) {
  if (!reply || !reply.streaks) return "";
  const own = reply.streaks.games ? reply.streaks.games[game] || 0 : 0;
  const team = reply.streaks.team || 0;
  const parts = [];
  if (own > 0) parts.push(`This game: ${streakText(own).toLowerCase()}`);
  if (team > 0) parts.push(`Team: ${streakText(team).toLowerCase()}`);
  if (reply.result && reply.result.onDay === false) parts.push("Past days are kept in history but do not count toward streaks");
  return parts.join(". ") + (parts.length ? "." : "");
}

/** The result as words: "Solved · 3 guesses" or "Not solved · 4 mistakes". */
export function resultText({ game, solved, score }) {
  const unit = SCORE_UNITS[game];
  const amount = unit ? plural(score, unit) : String(score);
  return `${solved ? "Solved" : "Not solved"} · ${amount}`;
}

const validEntry = (r) =>
  r &&
  typeof r.game === "string" &&
  SLUG_RE.test(r.game) &&
  typeof r.title === "string" &&
  typeof r.date === "string" &&
  DATE_RE.test(r.date) &&
  typeof r.solved === "boolean" &&
  Number.isInteger(r.score) &&
  typeof r.onDay === "boolean";

/**
 * The history API's results grouped by day, newest first:
 * [{date, solved, entries: [...]}] where solved is how many were solved.
 * Malformed entries are dropped.
 */
export function groupByDay(results) {
  if (!Array.isArray(results)) return [];
  const days = new Map();
  for (const r of results.filter(validEntry)) {
    if (!days.has(r.date)) days.set(r.date, []);
    days.get(r.date).push(r);
  }
  return [...days.keys()]
    .sort()
    .reverse()
    .map((date) => {
      const entries = days.get(date).sort((a, b) => a.title.localeCompare(b.title));
      return { date, solved: entries.filter((e) => e.solved).length, entries };
    });
}

/** "2 of 3 solved". */
export function dayText({ solved, entries }) {
  return `${solved} of ${entries.length} solved`;
}
