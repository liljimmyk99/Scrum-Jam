// "Pick for us" wheel logic. Pure: no DOM. Angles are degrees clockwise from
// the top, where the pointer is.
import { countText } from "./hub-logic.js";

/** The wheel drawing, in SVG user units. */
export const WHEEL = { size: 440, center: 220, radius: 214 };

const TURNS = 5;
const LABEL_LENGTH = 144; // rim inset to the Spin button
const LABEL_RADIUS = 130; // where a slice's width is measured
const CHAR_WIDTH = 0.56; // average glyph width per unit of font size
const MAX_FONT = 16;
const MIN_FONT = 11;

const COLORS = ["blue", "green", "orange", "purple"];

/** Slice fill at `index`; neighbors differ so the slices read apart. */
export const sliceColor = (index) => COLORS[index % COLORS.length];

const round = (value) => Math.round(value * 100) / 100;

function point(angle, radius) {
  const rad = (angle * Math.PI) / 180;
  return `${round(WHEEL.center + radius * Math.sin(rad))} ${round(WHEEL.center - radius * Math.cos(rad))}`;
}

/** The middle of slice `index` of `count`, before any rotation. */
export function sliceCenter(index, count) {
  return ((index + 0.5) * 360) / count;
}

/** SVG path data for one slice; a single slice is the whole disc. */
export function slicePath(index, count) {
  const { center: c, radius: r } = WHEEL;
  if (count === 1) return `M ${c} ${c - r} A ${r} ${r} 0 1 1 ${c} ${c + r} A ${r} ${r} 0 1 1 ${c} ${c - r} Z`;
  const step = 360 / count;
  return `M ${c} ${c} L ${point(index * step, r)} A ${r} ${r} 0 0 1 ${point((index + 1) * step, r)} Z`;
}

/**
 * A slice's name, sized (and if need be shortened) to fit between the button
 * and the rim: {text, size, rotate}. `rotate` turns a horizontal line of text
 * to lie along the middle of the slice.
 */
export function sliceLabel(name, index, count) {
  const sliceWidth = (2 * Math.PI * LABEL_RADIUS) / count;
  const fit = LABEL_LENGTH / (CHAR_WIDTH * name.length);
  // Rounded down: rounding up would shorten a name that fits.
  const size = Math.floor(Math.min(MAX_FONT, sliceWidth * 0.7, Math.max(MIN_FONT, fit)) * 100) / 100;
  const room = Math.floor(LABEL_LENGTH / (CHAR_WIDTH * size));
  const text = name.length > room ? `${name.slice(0, room - 1).trimEnd()}…` : name;
  return { text, size, rotate: round(sliceCenter(index, count) - 90) };
}

/** A random slice index; `random` returns [0, 1). */
export function pickIndex(count, random = Math.random) {
  return Math.min(count - 1, Math.floor(random() * count));
}

/**
 * The rotation that leaves slice `index` under the pointer, at least TURNS full
 * turns clockwise from the `current` rotation.
 */
export function targetRotation(current, index, count) {
  const base = Math.ceil(current / 360) * 360;
  return base + 360 * TURNS + (360 - sliceCenter(index, count));
}

/** Accessible name of the wheel image. */
export function wheelLabel(names) {
  return `A wheel with ${countText(names.length)}: ${names.join(", ")}`;
}
