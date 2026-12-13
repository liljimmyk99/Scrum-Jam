import test from "node:test";
import assert from "node:assert/strict";
import { statusText, votesText } from "../js/rooms/quick-polls-logic.js";

test("votes are counted in words", () => {
  assert.equal(votesText(1), "1 vote");
  assert.equal(votesText(0), "0 votes");
});

test("the status line follows the vote", () => {
  const view = { revealed: false, votesIn: 2, voters: 4, yourVote: null };
  assert.match(statusText(view, true), /hidden until everyone is in\. 2 of 4 in\./);
  assert.match(statusText({ ...view, yourVote: 0 }, true), /^Vote in/);
  assert.equal(statusText({ ...view, revealed: true }, false), "Here is how it split.");
});
