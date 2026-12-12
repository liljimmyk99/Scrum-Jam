import test from "node:test";
import assert from "node:assert/strict";
import {
  describeGuess,
  headline,
  isSpent,
  keyLabel,
  keyMarks,
  shareGrid,
  shareSummary,
  validate,
} from "../js/four-at-once-logic.js";

const all = (s) => Array(5).fill(s);
const puzzle = { boards: 4, tries: 9 };
// One guess, ABCDE, that solves board 1.
const reply = {
  status: "playing",
  boards: [
    { solvedOn: 1, results: [all("correct")] },
    { solvedOn: 0, results: [["present", "absent", "absent", "absent", "absent"]] },
    { solvedOn: 0, results: [["correct", "absent", "absent", "absent", "absent"]] },
    { solvedOn: 0, results: [all("absent")] },
  ],
};

test("key marks are per board and skip solved ones", () => {
  const marks = keyMarks(["ABCDE"], reply);
  assert.deepEqual(marks.A, ["done", "present", "correct", "absent"]);
  assert.equal(isSpent(marks.A), false);
  assert.equal(isSpent(marks.B), true);
  assert.equal(keyLabel("A", marks.A), "A, board 2 in the word, board 3 right spot");
  assert.equal(keyLabel("B", marks.B), "B, not in any open board");
  assert.equal(keyLabel("Z", marks.Z), "Z");
  assert.deepEqual(keyMarks([], null), {});
});

test("the summary names solved and open boards", () => {
  const text = describeGuess(["ABCDE"], reply);
  assert.match(text, /Board 1 solved\./);
  assert.match(text, /Board 2: A present, B absent/);
});

test("share text has numbers and squares, never letters", () => {
  const lost = { status: "lost", boards: [3, 5, 8, 0].map((solvedOn) => ({ solvedOn })) };
  const grid = shareGrid(lost).join("\n");
  assert.equal(grid, "3️⃣5️⃣\n8️⃣\u{1F7E5}");
  assert.doesNotMatch(grid, /[A-Za-z]/);
  assert.equal(shareSummary(lost, 9), "3/4 solved");
  assert.equal(headline(lost, 9), "Out of tries: 3 of 4 solved");
  const won = { status: "won", boards: [3, 5, 8, 6].map((solvedOn) => ({ solvedOn })) };
  assert.equal(shareSummary(won, 9), "8/9");
  assert.equal(headline(won, 9), "Solved all four in 8 of 9");
});

test("saved data is validated", () => {
  const data = { guesses: ["ABCDE"], reply };
  assert.deepEqual(validate(data, puzzle), data);
  assert.equal(validate(null, puzzle), null);
  assert.equal(validate({ guesses: [], reply }, puzzle), null);
  assert.equal(validate({ guesses: ["abc"], reply }, puzzle), null);
  assert.equal(validate({ guesses: ["ABCDE", "FGHIJ"], reply }, puzzle), null);
  assert.equal(validate({ guesses: ["ABCDE"], reply: { ...reply, status: "won" } }, puzzle), null);
  const won = {
    status: "won",
    boards: reply.boards.map(() => ({ solvedOn: 1, results: [all("correct")] })),
    answers: ["ABCDE", "ABCDE", "ABCDE", "ABCDE"],
  };
  assert.ok(validate({ guesses: ["ABCDE"], reply: won }, puzzle));
  assert.equal(validate({ guesses: ["ABCDE"], reply: { ...won, answers: undefined } }, puzzle), null);
});
