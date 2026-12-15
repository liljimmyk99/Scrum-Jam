import test from "node:test";
import assert from "node:assert/strict";
import {
  browseText,
  cards,
  countText,
  exampleResult,
  heroLabel,
  heroRows,
  isSample,
  tabLabel,
} from "../js/hub-logic.js";

const row = (guess, ...result) => ({ guess, result });
const game = {
  rows: [row("STORY", "absent", "absent", "absent", "present", "absent")],
  status: "playing",
};

test("cards link by mode and carry the tag", () => {
  const list = [{ slug: "word-hunt", title: "Word Hunt", blurb: "Find words." }];
  assert.deepEqual(cards(list, "solo"), [
    {
      name: "Word Hunt",
      blurb: "Find words.",
      tag: "Shared screen",
      href: "/word-hunt.html",
      playLabel: "Play Word Hunt",
    },
  ]);
  const [room] = cards([{ slug: "quick-polls", title: "Quick Polls" }], "room");
  assert.equal(room.href, "/room.html?game=quick-polls");
  assert.equal(room.tag, "Room link");
});

test("counts, with unknown and zero", () => {
  assert.equal(tabLabel("solo", 10), "Solve together · 10");
  assert.equal(tabLabel("room", null), "In a room");
  assert.equal(countText(1), "1 game");
  assert.equal(countText(null), "");
  assert.equal(browseText({ solo: 10, room: 6 }), "Browse all 16 games");
  assert.equal(browseText({ solo: 10, room: 0 }), "Browse all 10 games");
  assert.equal(browseText({ solo: 10, room: null }), "Browse all games");
});

test("hero rows: the sample before any guess, then saved guesses", () => {
  for (const none of [null, { rows: [], status: "playing" }]) {
    assert.ok(isSample(none));
    const sample = heroRows(none);
    assert.equal(sample.length, 6);
    assert.equal(sample[2].map((t) => t.letter).join(""), "GHOST");
    assert.ok(sample[2].every((t) => t.state === "correct"));
    assert.deepEqual(sample[3][0], { letter: "", state: null });
  }
  assert.ok(!isSample(game));
  const rows = heroRows(game);
  assert.deepEqual(rows[0][3], { letter: "R", state: "present" });
  assert.deepEqual(rows[1][0], { letter: "", state: null });
});

test("hero label says only what is saved", () => {
  assert.match(heroLabel(null), /^Example round, solved in 3 of 6/);
  assert.match(heroLabel(game), /1 of 6 guesses made\. Guess 1: S absent/);
  assert.match(heroLabel({ ...game, status: "won" }), /Solved in 1 of 6/);
});

test("example result uses the share format and has no letters", () => {
  const [header, ...squares] = exampleResult().split("\n");
  assert.equal(header, "Scrum Jam · Guess the Word · 4/6");
  assert.equal(squares.length, 4);
  assert.ok(squares.every((line) => [...line].length === 5 && !/[A-Za-z]/.test(line)));
});
