// Pure logic for Guess by Meaning. No DOM, no network.

const WORD_RE = /^[a-z]{2,15}$/;
const MAX_SAVED = 2000;

const TIERS = [
  { name: "Hot", min: 75 },
  { name: "Warm", min: 50 },
  { name: "Cool", min: 25 },
  { name: "Cold", min: 0 },
];

export function tier(score) {
  return TIERS.find((t) => score >= t.min).name;
}

/** The typed text as the server will read it, or null if it is not one word. */
export function normalize(text) {
  const word = String(text).trim().toLowerCase();
  return WORD_RE.test(word) ? word : null;
}

/** Closest first; equal scores keep the order they were guessed in. */
export function ranked(guesses) {
  return [...guesses].sort((a, b) => b.score - a.score);
}

export function countLabel(n) {
  return `${n} guess${n === 1 ? "" : "es"}`;
}

export function headline(status, guesses) {
  const n = countLabel(guesses.length);
  return status === "won" ? `Solved in ${n}` : `Gave up after ${n}`;
}

/** The tier tally for Copy result. It holds no words. */
export function shareLines(guesses) {
  const counts = TIERS.map((t) => [t.name, guesses.filter((g) => tier(g.score) === t.name).length]);
  const parts = counts.filter(([, n]) => n > 0).map(([name, n]) => `${name} ${n}`);
  return parts.length ? [parts.join(" · ")] : [];
}

/**
 * Saved data is {guesses: [{word, score}], status, answer?}. Returns a clean
 * copy, or null if it cannot be a game.
 */
export function validate(data) {
  if (!data || !Array.isArray(data.guesses) || data.guesses.length > MAX_SAVED) return null;
  if (!["playing", "won", "gaveup"].includes(data.status)) return null;
  const seen = new Set();
  const guesses = [];
  for (const g of data.guesses) {
    if (!g || typeof g.word !== "string" || !WORD_RE.test(g.word) || seen.has(g.word)) return null;
    if (!Number.isInteger(g.score) || g.score < 0 || g.score > 100) return null;
    seen.add(g.word);
    guesses.push({ word: g.word, score: g.score });
  }
  const solved = guesses.filter((g) => g.score === 100);
  if (solved.length !== (data.status === "won" ? 1 : 0)) return null;
  if (data.status === "playing") {
    return guesses.length ? { guesses, status: data.status } : null;
  }
  if (typeof data.answer !== "string" || !WORD_RE.test(data.answer)) return null;
  if (data.status === "won" && solved[0].word !== data.answer) return null;
  return { guesses, status: data.status, answer: data.answer };
}
