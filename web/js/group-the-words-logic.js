// Pure logic for Group the Words. No DOM, no network.

export const GROUP_SIZE = 4;
const SQUARES = ["\u{1F7E6}", "\u{1F7E9}", "\u{1F7E7}", "\u{1F7EA}"]; // blue, green, orange, purple

/** Add or remove a word from the selection (at most four). */
export function toggle(picked, word) {
  if (picked.includes(word)) return picked.filter((w) => w !== word);
  return picked.length < GROUP_SIZE ? [...picked, word] : picked;
}

/** A shuffled copy; `random` is Math.random in the page. */
export function shuffle(words, random) {
  const out = [...words];
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(random() * (i + 1));
    [out[i], out[j]] = [out[j], out[i]];
  }
  return out;
}

export function alreadyGuessed(guesses, picked) {
  const key = (words) => [...words].sort().join(" ");
  return guesses.some((g) => key(g) === key(picked));
}

/** The words still on the board. */
export function remaining(words, reply) {
  const found = new Set((reply ? reply.solved : []).flatMap((s) => s.words));
  return words.filter((w) => !found.has(w));
}

/** Saved data is {guesses, reply}; check it fits today's words. */
export function validate(data, puzzle) {
  if (!data || !Array.isArray(data.guesses) || data.guesses.length === 0) return null;
  const known = new Set(puzzle.words);
  const validGuess = (g) => Array.isArray(g) && g.length === GROUP_SIZE && g.every((w) => known.has(w));
  if (!data.guesses.every(validGuess)) return null;
  const r = data.reply;
  if (!r || !Array.isArray(r.results) || r.results.length !== data.guesses.length) return null;
  if (!Array.isArray(r.solved) || !["playing", "won", "lost"].includes(r.status)) return null;
  if (r.status !== "playing" && !Array.isArray(r.groups)) return null;
  return { guesses: data.guesses, reply: r };
}

export function headline(reply) {
  if (reply.status === "lost") return "Out of mistakes";
  const n = 4 - reply.mistakesLeft;
  return n === 0 ? "Solved with no mistakes" : `Solved with ${n} mistake${n === 1 ? "" : "s"}`;
}

/** One line per guess, a square per word in the color of its real set. */
export function shareSquares(guesses, groups) {
  const colorOf = new Map(groups.flatMap((g) => g.words.map((w) => [w, SQUARES[g.index]])));
  return guesses.map((g) => g.map((w) => colorOf.get(w) || "⬛").join(""));
}
