// Pure logic for Four at Once. No DOM, no network. Scoring happens on the
// server; typing is shared with Guess the Word (gtw-state.js).

export const WORD_LENGTH = 5;

const RANK = { absent: 1, present: 2, correct: 3 };
const STATES = Object.keys(RANK);
const KEYCAP = "️⃣"; // turns a digit into a keycap emoji
const UNSOLVED = "\u{1F7E5}"; // red square

export const solvedCount = (reply) => reply.boards.filter((b) => b.solvedOn > 0).length;

export const isOver = (reply) => reply !== null && reply.status !== "playing";

/**
 * What each guessed letter means on each board: letter -> one entry per board,
 * "correct", "present", "absent", or "done" for a solved board (nothing left
 * to learn there).
 */
export function keyMarks(guesses, reply) {
  const marks = {};
  if (!reply) return marks;
  for (const letter of new Set(guesses.join(""))) {
    marks[letter] = reply.boards.map((board) => {
      if (board.solvedOn > 0) return "done";
      let best = "absent";
      board.results.forEach((result, row) => {
        [...guesses[row]].forEach((ch, i) => {
          if (ch === letter && RANK[result[i]] > RANK[best]) best = result[i];
        });
      });
      return best;
    });
  }
  return marks;
}

/** True when a guessed letter is of no use on any board still open. */
export const isSpent = (boards) => boards.every((s) => s === "absent" || s === "done");

/** The spoken name of a letter key. */
export function keyLabel(letter, boards) {
  if (!boards) return letter;
  if (isSpent(boards)) return `${letter}, not in any open board`;
  const words = { correct: "right spot", present: "in the word" };
  const parts = boards.flatMap((s, i) => (words[s] ? [`board ${i + 1} ${words[s]}`] : []));
  return `${letter}, ${parts.join(", ")}`;
}

/** Screen reader summary of the latest guess. */
export function describeGuess(guesses, reply) {
  const n = guesses.length;
  const word = guesses[n - 1];
  const parts = reply.boards.flatMap((board, b) => {
    if (board.solvedOn === n) return [`Board ${b + 1} solved.`];
    if (board.solvedOn > 0) return [];
    const letters = board.results[n - 1].map((state, i) => `${word[i]} ${state}`);
    return [`Board ${b + 1}: ${letters.join(", ")}.`];
  });
  return [`Guess ${n}, ${word}.`, ...parts].join(" ");
}

export function headline(reply, tries) {
  if (reply.status === "lost") return `Out of tries: ${solvedCount(reply)} of 4 solved`;
  return `Solved all four in ${Math.max(...reply.boards.map((b) => b.solvedOn))} of ${tries}`;
}

/** The short score in the share header. */
export function shareSummary(reply, tries) {
  if (reply.status === "lost") return `${solvedCount(reply)}/4 solved`;
  return `${Math.max(...reply.boards.map((b) => b.solvedOn))}/${tries}`;
}

/** Two lines in board order: the guess that solved each board, never letters. */
export function shareGrid(reply) {
  const cells = reply.boards.map((b) => (b.solvedOn > 0 ? `${b.solvedOn}${KEYCAP}` : UNSOLVED));
  return [cells.slice(0, 2).join(""), cells.slice(2).join("")];
}

/** Saved data is {guesses, reply}; check it is a plausible game. */
export function validate(data, puzzle) {
  const word = /^[A-Z]{5}$/;
  if (!data || !Array.isArray(data.guesses)) return null;
  const { guesses, reply } = data;
  const n = guesses.length;
  if (n === 0 || n > puzzle.tries || !guesses.every((g) => typeof g === "string" && word.test(g))) return null;
  if (!reply || !Array.isArray(reply.boards) || reply.boards.length !== puzzle.boards) return null;
  const validRow = (r) => Array.isArray(r) && r.length === WORD_LENGTH && r.every((s) => STATES.includes(s));
  const validBoard = (b) =>
    b &&
    Number.isInteger(b.solvedOn) &&
    b.solvedOn >= 0 &&
    b.solvedOn <= n &&
    Array.isArray(b.results) &&
    b.results.length === (b.solvedOn || n) &&
    b.results.every(validRow);
  if (!reply.boards.every(validBoard)) return null;
  const all = solvedCount(reply) === puzzle.boards;
  const status = all ? "won" : n === puzzle.tries ? "lost" : "playing";
  if (reply.status !== status) return null;
  if (status !== "playing") {
    const a = reply.answers;
    if (!Array.isArray(a) || a.length !== puzzle.boards || !a.every((w) => typeof w === "string" && word.test(w))) {
      return null;
    }
  }
  return { guesses, reply };
}
