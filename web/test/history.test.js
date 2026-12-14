import test from "node:test";
import assert from "node:assert/strict";
import {
  SCORE_UNITS,
  cleanResult,
  dayText,
  endingStreakText,
  groupByDay,
  hubStreakText,
  resultText,
  streakText,
} from "../js/history-logic.js";

test("cleanResult keeps only a boolean and a small whole number", () => {
  assert.deepEqual(cleanResult({ solved: true, score: 3, name: "x" }), { solved: true, score: 3 });
  assert.deepEqual(cleanResult({ solved: false, score: 0 }), { solved: false, score: 0 });
  for (const bad of [
    null,
    {},
    { solved: "yes", score: 1 },
    { solved: true },
    { solved: true, score: -1 },
    { solved: true, score: 1.5 },
    { solved: true, score: 100000 },
    { solved: true, score: "3" },
  ]) {
    assert.equal(cleanResult(bad), null, JSON.stringify(bad));
  }
});

test("streakText", () => {
  assert.equal(streakText(0), "");
  assert.equal(streakText(undefined), "");
  assert.equal(streakText(1), "Solved 1 day running");
  assert.equal(streakText(12), "Solved 12 days running");
});

test("hubStreakText hides when history is off", () => {
  assert.equal(hubStreakText(null), null);
  assert.equal(hubStreakText({ enabled: false }), null);
  assert.equal(hubStreakText({ enabled: true, streaks: { team: 12, games: {} } }), "Solved 12 days running");
  assert.match(hubStreakText({ enabled: true, streaks: { team: 0, games: {} } }), /No streak yet/);
});

test("endingStreakText names the game's and the team's streaks", () => {
  const reply = { recorded: true, streaks: { team: 5, games: { "word-hunt": 2 } }, result: { onDay: true } };
  assert.equal(
    endingStreakText(reply, "word-hunt"),
    "This game: solved 2 days running. Team: solved 5 days running.",
  );
  assert.equal(endingStreakText(reply, "fix-the-grid"), "Team: solved 5 days running.");
  assert.equal(endingStreakText({ streaks: { team: 0, games: {} }, result: { onDay: true } }, "x"), "");
  assert.match(endingStreakText({ streaks: { team: 0, games: {} }, result: { onDay: false } }, "x"), /do not count/);
  assert.equal(endingStreakText(null, "x"), "");
});

test("resultText uses each game's unit", () => {
  assert.equal(resultText({ game: "guess-the-word", solved: true, score: 4 }), "Solved · 4 guesses");
  assert.equal(resultText({ game: "guess-the-word", solved: true, score: 1 }), "Solved · 1 guess");
  assert.equal(resultText({ game: "group-the-words", solved: false, score: 4 }), "Not solved · 4 mistakes");
  assert.equal(resultText({ game: "fix-the-grid", solved: true, score: 3 }), "Solved · 3 swaps left");
  assert.equal(resultText({ game: "crack-the-brackets", solved: true, score: 2 }), "Solved · 2 wrong answers");
  assert.equal(resultText({ game: "word-hunt", solved: true, score: 31 }), "Solved · 31 points");
  assert.equal(resultText({ game: "new-game", solved: true, score: 7 }), "Solved · 7");
  for (const unit of Object.values(SCORE_UNITS)) assert.equal(typeof unit, "string");
});

test("groupByDay sorts days newest first and drops malformed entries", () => {
  const e = (game, title, date, solved) => ({ game, title, date, solved, score: 1, onDay: true });
  const days = groupByDay([
    e("word-hunt", "Word Hunt", "2026-12-11", true),
    e("group-the-words", "Group the Words", "2026-12-12", false),
    e("fix-the-grid", "Fix the Grid", "2026-12-12", true),
    { game: "Bad Slug", title: "x", date: "2026-12-12", solved: true, score: 1, onDay: true },
    { game: "x", title: "x", date: "2026-12-12", solved: true, score: "1", onDay: true },
    null,
  ]);
  assert.deepEqual(
    days.map((d) => [d.date, d.solved, d.entries.map((x) => x.title)]),
    [
      ["2026-12-12", 1, ["Fix the Grid", "Group the Words"]],
      ["2026-12-11", 1, ["Word Hunt"]],
    ],
  );
  assert.equal(dayText(days[0]), "1 of 2 solved");
  assert.deepEqual(groupByDay(undefined), []);
});
