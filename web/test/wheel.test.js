import test from "node:test";
import assert from "node:assert/strict";
import {
  WHEEL,
  pickIndex,
  sliceColor,
  sliceCenter,
  sliceLabel,
  slicePath,
  targetRotation,
  wheelLabel,
} from "../js/wheel-logic.js";

test("slice paths start at the top and go clockwise", () => {
  assert.equal(slicePath(0, 4), "M 220 220 L 220 6 A 214 214 0 0 1 434 220 Z");
  assert.equal(slicePath(2, 4), "M 220 220 L 220 434 A 214 214 0 0 1 6 220 Z");
});

test("a single slice is the whole disc", () => {
  assert.equal(slicePath(0, 1).match(/A /g).length, 2);
  assert.equal(sliceCenter(0, 1), 180);
});

test("labels shrink, then shorten, to fit", () => {
  assert.deepEqual(sliceLabel("Word Hunt", 0, 10), { text: "Word Hunt", size: 16, rotate: -72 });
  const long = sliceLabel("Guess the Equation", 0, 10);
  assert.equal(long.text, "Guess the Equation");
  assert.ok(long.size < 16 && long.size >= 11);
  const longer = sliceLabel("An extraordinarily long game name indeed", 0, 10);
  assert.ok(longer.text.endsWith("…") && longer.text.length < 25);
  assert.equal(longer.size, 11);
  assert.ok(sliceLabel("Word Hunt", 0, 100).size < 11);
});

test("pick stays in range", () => {
  assert.equal(pickIndex(6, () => 0), 0);
  assert.equal(pickIndex(6, () => 0.999999), 5);
  assert.equal(pickIndex(1, () => 0.5), 0);
});

test("target rotation lands the picked slice under the pointer, turning forward", () => {
  for (const count of [1, 2, 6, 10, 11]) {
    let rotation = 0;
    for (let index = 0; index < count; index++) {
      const next = targetRotation(rotation, index, count);
      assert.ok(next - rotation >= 360 * 5);
      const atTop = (sliceCenter(index, count) + next) % 360;
      assert.ok(Math.min(atTop, 360 - atTop) < 1e-6, `count ${count}, index ${index}`);
      rotation = next;
    }
  }
});

test("wheel label lists the games", () => {
  assert.equal(wheelLabel(["Word Hunt"]), "A wheel with 1 game: Word Hunt");
  assert.equal(wheelLabel(["A", "B"]), "A wheel with 2 games: A, B");
  assert.equal(WHEEL.center * 2, WHEEL.size);
});

test("slice colors cycle", () => {
  assert.deepEqual([0, 1, 2, 3, 4, 5].map(sliceColor), ["blue", "green", "orange", "purple", "blue", "green"]);
});
