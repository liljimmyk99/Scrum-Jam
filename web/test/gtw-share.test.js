import test from "node:test";
import assert from "node:assert/strict";
import { endingHeadline, shareText } from "../js/gtw-share.js";

const row = (guess, result) => ({ guess, result });
const won = {
  date: "d",
  status: "won",
  answer: "EAGLE",
  rows: [
    row("CRANE", ["absent", "absent", "present", "absent", "correct"]),
    row("EAGLE", ["correct", "correct", "correct", "correct", "correct"]),
  ],
};

test("share text for a win has score, squares and no letters", () => {
  const t = shareText(won);
  assert.equal(t, "Scrum Jam · Guess the Word · 2/6\n⬛⬛\u{1F7E8}⬛\u{1F7E9}\n\u{1F7E9}\u{1F7E9}\u{1F7E9}\u{1F7E9}\u{1F7E9}");
  assert.doesNotMatch(t.split("\n").slice(1).join(""), /[A-Za-z]/);
  assert.equal(t.includes("EAGLE"), false);
  assert.equal(t.includes("CRANE"), false);
});

test("share text for a loss uses X/6 and six rows", () => {
  const rows = Array.from({ length: 6 }, () => row("CRANE", ["absent", "absent", "absent", "absent", "absent"]));
  const t = shareText({ date: "d", status: "lost", answer: "MERGE", rows });
  const lines = t.split("\n");
  assert.equal(lines[0], "Scrum Jam · Guess the Word · X/6");
  assert.equal(lines.length, 7);
  assert.equal(t.includes("MERGE"), false);
});

test("headlines", () => {
  assert.equal(endingHeadline(won), "Solved in 2 of 6");
  assert.equal(endingHeadline({ status: "lost", answer: "MERGE", rows: [] }), "Out of tries. The word was MERGE");
});
