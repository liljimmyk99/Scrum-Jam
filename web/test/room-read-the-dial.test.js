import test from "node:test";
import assert from "node:assert/strict";
import { anchorFor, dialText, lanes, leadText, newsText, statusText, throttle } from "../js/rooms/read-the-dial-logic.js";

const view = {
  turn: 1,
  total: 4,
  phase: "guess",
  pair: ["Cold", "Hot"],
  clueGiver: { id: "p1", name: "Ann" },
  role: "guesser",
  clue: "Tea",
  markers: [{ id: "p2", name: "Bo", value: 62, happy: true }],
  guess: 62,
  teamPoints: 0,
};

test("close markers go on separate rows", () => {
  const got = lanes([{ value: 60 }, { value: 58 }, { value: 70 }, { value: 63 }]);
  assert.deepEqual(got.map((m) => [m.value, m.lane]), [[58, 0], [60, 1], [63, 2], [70, 0]]);
});

test("labels near the ends stay on the dial", () => {
  assert.equal(anchorFor(0), "start");
  assert.equal(anchorFor(50), "middle");
  assert.equal(anchorFor(100), "end");
});

test("the dial is described without a target it does not have", () => {
  const text = dialText(view);
  assert.match(text, /team guess is at 62.*Bo 62/);
  assert.doesNotMatch(text, /target/);
  assert.match(dialText({ ...view, target: 40 }), /target is at 40/);
});

test("the lines follow the phase", () => {
  assert.match(leadText(view), /^Ann knows/);
  assert.match(statusText(view), /1 ready/);
  assert.equal(newsText(view), "The clue is: Tea.");
  const reveal = { ...view, phase: "reveal", target: 60, points: 4, teamPoints: 4 };
  assert.equal(statusText(reveal), "Target 60, team guess 62: 4 points. Team total 4.");
  assert.match(statusText({ ...reveal, guess: null, points: 0 }), /Nobody placed a marker/);
  assert.equal(leadText({ ...reveal, skipped: true }), "No clue this turn.");
});

test("sends are spaced out and the last value always goes", () => {
  let time = 0;
  let pending = null;
  const sent = [];
  const t = throttle((v) => sent.push(v), 750, {
    now: () => time,
    later: (fn, ms) => (pending = { fn, at: time + ms }),
    clear: () => (pending = null),
  });
  t.push(1);
  t.push(2);
  t.push(3);
  assert.deepEqual(sent, [1]);
  assert.equal(pending.at, 750);
  time = 750;
  pending.fn();
  assert.deepEqual(sent, [1, 3]);
  t.push(4);
  t.flush();
  t.push(5);
  t.cancel();
  assert.deepEqual(sent, [1, 3, 4]);
  assert.equal(pending, null);
});
