import test from "node:test";
import assert from "node:assert/strict";
import {
  clueProblem,
  hintText,
  lastText,
  leftText,
  progressText,
  roleText,
  rosterText,
  tileAction,
  tileLabel,
  tileName,
} from "../js/rooms/team-clues-logic.js";

const person = (id) => ({ id, name: id });
const blue = { team: "blue", left: 6, clueGiver: person("Ann"), picker: person("Bo"), members: ["Ann", "Bo", "Cy"].map(person) };
const view = { phase: "guess", team: "blue", yourTeam: "blue", role: "picker", teams: [blue], guesses: 1, clue: { word: "WATER", count: 2 } };

test("only the team on turn can act on the grid", () => {
  assert.equal(tileAction(view), "guess");
  assert.equal(tileAction({ ...view, role: "suggester" }), "suggest");
  assert.equal(tileAction({ ...view, role: "cluegiver" }), null);
  assert.equal(tileAction({ ...view, role: "sidelined" }), null);
  assert.equal(tileAction({ ...view, yourTeam: "orange" }), null);
  assert.equal(tileAction({ ...view, phase: "clue" }), null);
  assert.match(hintText({ ...view, role: "suggester" }), /Bo is picking for Blue/);
  assert.equal(hintText({ ...view, phase: "over" }), "");
});

test("the status lines", () => {
  assert.equal(leftText(blue), "Blue: 6 left");
  assert.equal(progressText(view), "Blue is guessing. 1 of 2 found.");
  assert.equal(progressText({ ...view, phase: "clue" }), "Waiting for Ann's clue.");
  assert.match(progressText({ ...view, phase: "over", winner: "orange" }), /^Orange wins/);
  assert.match(progressText({ ...view, phase: "over" }), /tie/);
  assert.equal(lastText(undefined), "");
  assert.equal(lastText({ team: "blue", reason: "miss", word: "CLOUD", color: "neutral" }), "Blue guessed CLOUD: Neutral. Turn over.");
  assert.equal(lastText({ team: "orange", reason: "noclue" }), "Orange got no clue in time.");
  assert.equal(roleText({ role: "watcher" }), "You are watching.");
  assert.match(roleText(view), /on Blue\. You pick/);
  assert.equal(rosterText(blue), "Blue: Ann gives clues, Bo picks. With Cy.");
});

test("a clue is one word that is not on the grid", () => {
  const tiles = [{ word: "RIVER" }];
  assert.equal(clueProblem(" water ", tiles), "");
  assert.match(clueProblem("", tiles), /Type/);
  assert.match(clueProblem("two words", tiles), /no spaces/);
  assert.match(clueProblem("River", tiles), /on the grid/);
});

test("tiles say their color in words", () => {
  assert.equal(tileLabel({ word: "A" }), "");
  assert.equal(tileLabel({ word: "A", color: "neutral" }), "Neutral");
  assert.equal(tileLabel({ word: "A", key: "blue" }), "Key: Blue");
  assert.equal(tileName({ word: "A", suggestions: ["Cy"] }, "guess"), "Guess A, suggested by Cy");
  assert.equal(tileName({ word: "A", color: "orange" }, "guess"), "A, revealed Orange");
});
