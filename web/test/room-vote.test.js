import test from "node:test";
import assert from "node:assert/strict";
import {
  defaultOptions,
  lastTurnRows,
  lastTurnText,
  secondsLabel,
  statusLine,
  tallyRows,
  turnNews,
  votedLine,
} from "../js/rooms/vote-logic.js";

const names = { a: "Ann", b: "Bob", c: "Cy" };
const nameOf = (id) => names[id] ?? "Someone";

const open = {
  game: "guess-the-word",
  turn: 2,
  over: false,
  team: { actions: ["SLATE"], reply: {}, status: "playing" },
  tally: [{ action: "ABOUT", count: 2 }, { action: "CRANE", count: 1 }],
  voted: ["a", "b", "c"],
};

test("the host starts from the defaults", () => {
  const setup = { games: [{ slug: "guess-the-word", title: "Guess the Word" }], seconds: [20, 30, 60], defaultSeconds: 30 };
  assert.deepEqual(defaultOptions(setup), { game: "guess-the-word", date: "", seconds: 30 });
  assert.equal(secondsLabel(20), "20 seconds a turn");
});

test("the open tally names guesses and counts, never voters", () => {
  assert.deepEqual(tallyRows(open), [
    { text: "ABOUT", count: 2, label: "2 votes" },
    { text: "CRANE", count: 1, label: "1 vote" },
  ]);
  assert.equal(votedLine(open, 4), "Votes in: 3 of 4");
  assert.equal(votedLine({ ...open, over: true }, 4), "Voting is closed.");
  const eq = { ...open, game: "guess-the-equation", tally: [{ action: "6*9-7=47", count: 1 }] };
  assert.equal(tallyRows(eq)[0].text, "6×9-7=47");
});

test("a closed turn says what was played and breaks ties out loud", () => {
  const last = {
    turn: 1,
    played: "SLATE",
    by: "b",
    tie: true,
    options: [{ action: "SLATE", count: 2, voters: ["b", "c"] }, { action: "ABOUT", count: 2, voters: ["a", "x"] }],
  };
  assert.equal(lastTurnText(last, "guess-the-word", nameOf), "Turn 1: SLATE was played with 2 of 4 votes. It was a tie; Bob suggested it first.");
  assert.equal(lastTurnText({ ...last, tie: false }, "guess-the-word", nameOf), "Turn 1: SLATE was played with 2 of 4 votes.");
  assert.equal(lastTurnText({ turn: 3, tie: false, options: [] }, "guess-the-word", nameOf), "Turn 3: nobody voted, so no guess was played.");
  assert.equal(lastTurnText(undefined, "guess-the-word", nameOf), "");
  assert.deepEqual(lastTurnRows(last, "guess-the-word", nameOf), [
    { text: "SLATE", count: 2, label: "2 votes", voters: "Bob, Cy" },
    { text: "ABOUT", count: 2, label: "2 votes", voters: "Ann, Someone" },
  ]);
  const groups = { turn: 1, played: ["CARD", "KEY", "SKATE", "SURF"], by: "a", tie: false, options: [{ action: ["CARD", "KEY", "SKATE", "SURF"], count: 1, voters: ["a"] }] };
  assert.equal(lastTurnText(groups, "group-the-words", nameOf), "Turn 1: CARD, KEY, SKATE, SURF was played with 1 of 1 vote.");
});

test("the status line follows the player and the end", () => {
  assert.equal(statusLine(open), "You are watching. The team is voting.");
  assert.equal(statusLine({ ...open, you: { vote: null } }), "Send your guess for this turn.");
  assert.equal(statusLine({ ...open, you: { vote: "ABOUT" } }), "Your vote: ABOUT. You can change it until the turn closes.");
  const solved = { ...open, over: true, team: { actions: ["SLATE", "CRANE"], status: "solved" } };
  assert.equal(statusLine(solved), "The team solved it in 2 guesses.");
  assert.equal(statusLine({ ...solved, team: { actions: [], status: "failed" }, stalled: true }), "Nobody voted for three turns, so the game ended.");
  assert.equal(statusLine({ ...solved, team: { actions: ["A"], status: "failed" } }), "Out of tries.");
});

test("closed turns and the end are announced once", () => {
  const last = { turn: 1, played: "SLATE", by: "b", tie: false, options: [{ action: "SLATE", count: 3, voters: ["a", "b", "c"] }] };
  const after = { ...open, last };
  assert.deepEqual(turnNews(null, after, nameOf), []);
  assert.deepEqual(turnNews(open, after, nameOf), ["Turn 1: SLATE was played with 3 of 3 votes."]);
  assert.deepEqual(turnNews(after, after, nameOf), []);
  const end = { ...after, over: true, last: { ...last, turn: 2, played: "CRANE" }, team: { actions: ["SLATE", "CRANE"], status: "solved" }, answer: ["CRANE"] };
  assert.deepEqual(turnNews(after, end, nameOf), [
    "Turn 2: CRANE was played with 3 of 3 votes.",
    "The team solved it in 2 guesses.",
    "The answer is CRANE.",
  ]);
});
