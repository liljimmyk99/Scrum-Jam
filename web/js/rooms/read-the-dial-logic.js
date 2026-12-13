// The parts of Read the Dial that need no DOM.

/** Markers closer than this on the 0-100 dial go on separate rows. */
export const LANE_GAP = 8;

/** How far from the target each score reaches, widest first. */
export const BANDS = [
  { within: 20, points: 2 },
  { within: 12, points: 3 },
  { within: 5, points: 4 },
];

export function pointsText(n) {
  return `${n} ${n === 1 ? "point" : "points"}`;
}

/** Give each marker a row, so that neighbors do not cover each other. */
export function lanes(markers, gap = LANE_GAP) {
  const ends = []; // the last value on each row
  return [...markers]
    .sort((a, b) => a.value - b.value)
    .map((m) => {
      let lane = ends.findIndex((end) => m.value - end >= gap);
      if (lane === -1) lane = ends.length;
      ends[lane] = m.value;
      return { ...m, lane };
    });
}

/** Keep a label near either end of the dial from running off it. */
export function anchorFor(value) {
  if (value < 12) return "start";
  return value > 88 ? "end" : "middle";
}

/** What the dial shows, in words. */
export function dialText(view) {
  const parts = [`A dial running from ${view.pair[0]} at 0 to ${view.pair[1]} at 100.`];
  if (view.target !== undefined) parts.push(`The target is at ${view.target}.`);
  if (view.guess !== null) parts.push(`The team guess is at ${view.guess}.`);
  if (view.markers.length) parts.push(`Markers: ${view.markers.map((m) => `${m.name} ${m.value}`).join(", ")}.`);
  return parts.join(" ");
}

/** The line above the clue. */
export function leadText(view) {
  const name = view.clueGiver.name;
  const mine = view.role === "giver";
  if (view.skipped) return "No clue this turn.";
  if (view.phase === "clue") {
    if (mine) return "Only you can see the target. Give a short clue, with no numbers.";
    return `${name} knows where the target is. Waiting for their clue.`;
  }
  if (mine) return "Your clue:";
  return view.phase === "guess" ? `${name} knows where the target is. Their clue:` : `${name}'s clue:`;
}

/** The line under the dial. */
export function statusText(view) {
  if (view.phase === "reveal") {
    if (view.skipped) return `The target was at ${view.target}.`;
    if (view.guess === null) return `The target was at ${view.target}. Nobody placed a marker.`;
    return `Target ${view.target}, team guess ${view.guess}: ${pointsText(view.points)}. Team total ${view.teamPoints}.`;
  }
  if (view.phase === "clue") {
    return view.handedOver ? "The turn was handed on, with a new target." : "";
  }
  const ready = view.markers.filter((m) => m.happy).length;
  const how = view.role === "giver" ? "No hints now." : "The team guess is the middle of the group.";
  return `${how} ${ready} ready.`;
}

/** What to tell a screen reader when the phase changes. */
export function newsText(view) {
  if (view.phase === "clue") {
    const who = view.role === "giver" ? `Your clue. The target is at ${view.target}.` : `${view.clueGiver.name} is writing a clue.`;
    return `Turn ${view.turn} of ${view.total}. ${view.pair[0]} or ${view.pair[1]}. ${who}`;
  }
  if (view.phase === "guess") return `The clue is: ${view.clue}.`;
  return statusText(view);
}

/**
 * Calls `send` at most once every `interval` ms, always ending with the last
 * value pushed. flush() sends a waiting value now; cancel() drops it.
 */
export function throttle(send, interval, { now = Date.now, later = setTimeout, clear = clearTimeout } = {}) {
  let last = -Infinity;
  let timer = null;
  let waiting = null; // {value} until sent
  const cancel = () => {
    if (timer !== null) clear(timer);
    timer = null;
    waiting = null;
  };
  const flush = () => {
    if (!waiting) return;
    const { value } = waiting;
    cancel();
    last = now();
    send(value);
  };
  return {
    push(value) {
      waiting = { value };
      if (timer !== null) return;
      const wait = last + interval - now();
      if (wait <= 0) flush();
      else timer = later(flush, wait);
    },
    flush,
    cancel,
  };
}
