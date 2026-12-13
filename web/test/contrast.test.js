// Contrast of the color pairs the UI relies on, read from theme.css. WCAG 2.1:
// 4.5:1 for text, 3:1 for the edges of controls and state markers.
import test from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";

const css = readFileSync(new URL("../css/theme.css", import.meta.url), "utf8");
const root = /:root\s*\{([^}]*)\}/.exec(css)[1];
const colors = new Map([...root.matchAll(/--color-([\w-]+):\s*(#[0-9a-f]{6})\s*;/gi)].map(([, name, hex]) => [name, hex]));

function luminance(name) {
  const hex = colors.get(name);
  assert.ok(hex, `--color-${name} is not a #rrggbb color in :root`);
  const [r, g, b] = [1, 3, 5].map((i) => {
    const c = parseInt(hex.slice(i, i + 2), 16) / 255;
    return c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

function ratio(a, b) {
  const [low, high] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (high + 0.05) / (low + 0.05);
}

// [foreground, [backgrounds it is used on]]
const TEXT = [
  ["text", ["bg", "card", "tile", "chip", "active", "highlight", "absent"]],
  ["muted", ["bg", "card", "tile", "chip", "active", "highlight"]],
  ["on-accent", ["blue", "green", "orange", "purple", "text"]],
  ["blue", ["bg", "card"]], // links
  ["green", ["bg", "card", "tile", "active"]],
  ["orange", ["bg", "card", "tile", "active"]],
  ["purple", ["bg"]], // the "Today's puzzle" tag
];

const EDGES = [
  ["outline", ["bg", "card", "tile"]], // inputs, crossword squares, the dial
  ["blue", ["bg", "card", "tile"]], // focus ring and selection
  ["muted", ["bg", "active"]], // the crossword's active word
];

for (const [pairs, min] of [[TEXT, 4.5], [EDGES, 3]]) {
  for (const [fore, backs] of pairs) {
    test(`${fore} reaches ${min}:1`, () => {
      for (const back of backs) {
        const got = ratio(fore, back);
        assert.ok(got >= min, `${fore} on ${back} is ${got.toFixed(2)}:1`);
      }
    });
  }
}
