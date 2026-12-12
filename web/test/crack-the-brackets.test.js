import test from "node:test";
import assert from "node:assert/strict";
import { headline, isOpen, normalize, shareLines, summary, validate } from "../js/crack-the-brackets-logic.js";

const view = [
  { text: "The " },
  { clue: { id: 1, parts: [{ text: "outer " }, { clue: { id: 0, parts: [{ text: "inner" }] } }] } },
];
const puzzle = { view, total: 2 };
const playing = { view, total: 2, solved: 0, status: "playing" };
const answers = [
  { clue: "inner", answer: "SECRET", solved: true },
  { clue: "outer SECRET", answer: "HIDDEN", solved: false },
];
const ended = { ...playing, solved: 1, status: "gave_up", answers };

test("guesses are normalized like the server", () => {
  assert.equal(normalize(" Stand-up! "), "STANDUP");
  assert.equal(normalize(" - "), "");
});

test("only the innermost unsolved clue is open", () => {
  const outer = view[1].clue;
  assert.equal(isOpen(outer), false);
  assert.equal(isOpen(outer.parts[1].clue), true);
  assert.equal(isOpen({ id: 1, parts: [{ clue: { id: 0, answer: "X" } }] }), true);
});

test("the result has counts and squares but no words", () => {
  const text = [headline(ended), summary(ended, 1), ...shareLines(ended)].join("\n");
  assert.equal(summary(ended, 1), "1 of 2 clues solved, 1 wrong answer");
  assert.deepEqual(shareLines(ended), ["\u{1F7E9}\u{2B1B}"]);
  assert.doesNotMatch(text, /SECRET|HIDDEN|inner|outer/);
});

test("saved data is validated", () => {
  const data = { solved: [], wrong: ["NOPE"], reply: playing };
  assert.deepEqual(validate(data, puzzle), data);
  assert.ok(validate({ solved: ["SECRET"], wrong: [], reply: ended }, puzzle));
  assert.equal(validate({ ...data, solved: ["SECRET"] }, puzzle), null);
  assert.equal(validate({ ...data, reply: { ...playing, total: 3 } }, puzzle), null);
  assert.equal(validate({ ...data, reply: { ...playing, status: "gave_up" } }, puzzle), null);
  assert.equal(validate({ ...data, reply: { ...playing, view: [{ clue: { id: 0 } }] } }, puzzle), null);
  assert.equal(validate(null, puzzle), null);
});
