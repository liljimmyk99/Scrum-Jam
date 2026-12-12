// Pure logic for Crack the Brackets. No DOM, no network.

export const MAX_GUESS = 40;
const MAX_WRONG = 500;
const SOLVED_SQUARE = "\u{1F7E9}";
const REVEALED_SQUARE = "\u{2B1B}";

/** Upper case, letters and digits only, matching the server. */
export function normalize(text) {
  return String(text)
    .replace(/[^a-z0-9]/gi, "")
    .toUpperCase();
}

/** Whether a clue can be answered now: unsolved, with nothing unsolved inside. */
export function isOpen(clue) {
  return !clue.answer && clue.parts.every((p) => !p.clue || Boolean(p.clue.answer));
}

export function progress(solved, total) {
  return `${solved} of ${total} clues solved`;
}

export function headline(reply) {
  return reply.status === "gave_up" ? "Answers revealed" : "Cracked every bracket";
}

const wrongText = (n) => `${n} wrong answer${n === 1 ? "" : "s"}`;

export function summary(reply, wrong) {
  return `${progress(reply.solved, reply.total)}, ${wrongText(wrong)}`;
}

/** One square per clue, innermost first: solved or revealed. No words. */
export function shareLines(reply) {
  return [reply.answers.map((a) => (a.solved ? SOLVED_SQUARE : REVEALED_SQUARE)).join("")];
}

const isText = (s) => typeof s === "string" && s.length > 0;

function validSegments(segments, depth) {
  if (!Array.isArray(segments) || depth > 4) return false;
  return segments.every((s) => {
    if (!s) return false;
    if (!s.clue) return isText(s.text);
    const c = s.clue;
    if (!Number.isInteger(c.id)) return false;
    return c.answer === undefined ? validSegments(c.parts, depth + 1) : isText(c.answer);
  });
}

const validStrings = (list, max) => Array.isArray(list) && list.length <= max && list.every(isText);

/** Saved data is {solved, wrong, reply}; check it fits today's puzzle. */
export function validate(data, puzzle) {
  if (!data || !validStrings(data.solved, puzzle.total) || !validStrings(data.wrong, MAX_WRONG)) return null;
  const r = data.reply;
  if (!r || r.total !== puzzle.total || r.solved !== data.solved.length || !validSegments(r.view, 0)) return null;
  if (!["playing", "solved", "gave_up"].includes(r.status)) return null;
  if (r.status !== "playing") {
    const ok = (a) => a && isText(a.clue) && isText(a.answer) && typeof a.solved === "boolean";
    if (!Array.isArray(r.answers) || r.answers.length !== puzzle.total || !r.answers.every(ok)) return null;
  }
  return { solved: data.solved, wrong: data.wrong, reply: r };
}
