import test from "node:test";
import assert from "node:assert/strict";
import { headline, normalize, ranked, shareLines, tier, validate } from "../js/guess-by-meaning-logic.js";

const guesses = [
  { word: "island", score: 87 },
  { word: "lawyer", score: 7 },
  { word: "boat", score: 60 },
  { word: "sea", score: 99 },
];

test("tiers have these edges", () => {
  assert.deepEqual([100, 75, 74, 50, 49, 25, 24, 0].map(tier), ["Hot", "Hot", "Warm", "Warm", "Cool", "Cool", "Cold", "Cold"]);
});

test("input is normalized or refused", () => {
  assert.equal(normalize("  Sea "), "sea");
  for (const bad of ["", "a", "two words", "x1", "a".repeat(16)]) assert.equal(normalize(bad), null);
});

test("closest first without changing the history", () => {
  assert.deepEqual(ranked(guesses).map((g) => g.word), ["sea", "island", "boat", "lawyer"]);
  assert.equal(guesses[0].word, "island");
});

test("share text has no words", () => {
  const text = [headline("gaveup", guesses), ...shareLines(guesses)].join("\n");
  assert.equal(text, "Gave up after 4 guesses\nHot 2 · Warm 1 · Cold 1");
  assert.equal(headline("won", [guesses[0]]), "Solved in 1 guess");
  assert.deepEqual(shareLines([]), []);
});

test("saved games are validated", () => {
  const playing = { guesses, status: "playing" };
  assert.deepEqual(validate(playing), playing);
  const won = { guesses: [...guesses, { word: "ocean", score: 100 }], status: "won", answer: "ocean" };
  assert.deepEqual(validate(won), won);
  const gaveUp = { guesses: [], status: "gaveup", answer: "ocean" };
  assert.deepEqual(validate(gaveUp), gaveUp);
  for (const bad of [
    null,
    { guesses: [], status: "playing" },
    { guesses, status: "won", answer: "ocean" },
    { guesses, status: "gaveup" },
    { guesses: [guesses[0], guesses[0]], status: "playing" },
    { guesses: [{ word: "<b>", score: 1 }], status: "playing" },
    { guesses: [{ word: "sea", score: 101 }], status: "playing" },
    { ...won, answer: "lake" },
  ]) {
    assert.equal(validate(bad), null);
  }
});
