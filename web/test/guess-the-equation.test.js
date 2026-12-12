import test from "node:test";
import assert from "node:assert/strict";
import {
  charFor,
  display,
  erase,
  headline,
  keyStates,
  score,
  shareSquares,
  typeChar,
  validate,
} from "../js/guess-the-equation-logic.js";

const row = (s) => [...s].map((c) => ({ c: "correct", p: "present", a: "absent" })[c]);
const playing = { results: [row("aaaaaccc")], status: "playing" };

test("keys, including * and / shown as × and ÷", () => {
  assert.equal(charFor("*"), "*");
  assert.equal(charFor("×"), "*");
  assert.equal(charFor("/"), "/");
  assert.equal(charFor("a"), null);
  assert.equal(charFor("Enter"), null);
  assert.equal(display("6*9/2=27"), "6×9÷2=27");
});

test("typing stops at eight and backspace removes one", () => {
  assert.equal(typeChar("1234567", "8"), "12345678");
  assert.equal(typeChar("12345678", "9"), "12345678");
  assert.equal(erase("12"), "1");
  assert.equal(erase(""), "");
});

test("a key keeps the best state found", () => {
  const states = keyStates(["11111111", "11111111"], [row("apaaaaaa"), row("aacaaaaa")]);
  assert.equal(states["1"], "correct");
  assert.equal(keyStates(["11111111"], [row("apaaaaaa")])["1"], "present");
});

test("share text is squares only", () => {
  assert.deepEqual(shareSquares([row("cpacpaca")]).map((l) => [...l].length), [8]);
  assert.match(shareSquares([row("cpacpaca")])[0], /^(\u{1F7E9}|\u{1F7E7}|⬛)+$/u);
  assert.equal(score(["x", "y"], { status: "won" }), "2/6");
  assert.equal(score(["x"], { status: "lost" }), "X/6");
  assert.equal(headline(["x"], { status: "won" }), "Solved in 1 of 6");
});

test("saved data is validated", () => {
  const data = { guesses: ["12+35=47"], reply: playing };
  assert.deepEqual(validate(data), data);
  assert.equal(validate(null), null);
  assert.equal(validate({ guesses: ["<img>"], reply: playing }), null);
  assert.equal(validate({ guesses: [], reply: { results: [], status: "playing" } }), null);
  assert.equal(validate({ ...data, reply: { ...playing, status: "won" } }), null);
  assert.equal(validate({ ...data, reply: { results: [row("aaa")], status: "playing" } }), null);
  assert.equal(validate({ ...data, reply: { results: [["toString"]], status: "playing" } }), null);
});
