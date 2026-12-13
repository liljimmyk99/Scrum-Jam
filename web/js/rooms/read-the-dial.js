// Read the Dial: a clue, a dial and everyone's marker on it
// (internal/games/readthedial).
import { avatarIndex, initial } from "../room-logic.js";
import { button, el } from "../shared/widgets.js";
import { countdown, loadStyle, playerChip, setText } from "./common.js";
import { anchorFor, BANDS, dialText, lanes, leadText, newsText, statusText, throttle } from "./read-the-dial-logic.js";

export const messages = {
  too_late: "That turn has moved on.",
  not_clue_giver: "Someone else is giving the clue now.",
  clue_giver_waits: "You gave the clue, so the others place the markers.",
  no_markers: "Nobody has placed a marker yet.",
};

// A connection may send 120 messages a minute; this is at most 80.
const SEND_EVERY_MS = 750;
const SVG_NS = "http://www.w3.org/2000/svg";
const TRACK_Y = 40;
const MARKER_Y = 68;
const ROW = 28;

function svg(tag, attributes, text) {
  const node = document.createElementNS(SVG_NS, tag);
  for (const [name, value] of Object.entries(attributes)) node.setAttribute(name, String(value));
  if (text !== undefined) node.textContent = text;
  return node;
}

/** A group placed at `value` along the dial; its children are drawn around x = 0. */
function at(value, className) {
  return svg("svg", { x: `${value}%`, overflow: "visible", class: className });
}

function drawDial(dial, view) {
  const placed = lanes(view.markers);
  const rows = Math.max(1, ...placed.map((m) => m.lane + 1));
  const bottom = MARKER_Y + rows * ROW;
  dial.setAttribute("height", String(bottom + 20));
  dial.setAttribute("aria-label", dialText(view));
  dial.textContent = "";
  dial.appendChild(svg("rect", { x: 0, y: TRACK_Y, width: "100%", height: 16, rx: 8, class: "dial-track" }));

  const target = view.target;
  if (target !== undefined) {
    for (const band of BANDS) {
      const from = Math.max(0, target - band.within);
      const width = Math.min(100, target + band.within) - from;
      dial.appendChild(svg("rect", { x: `${from}%`, y: TRACK_Y, width: `${width}%`, height: 16, class: "dial-band" }));
    }
  }
  dial.appendChild(svg("line", { x1: "50%", x2: "50%", y1: TRACK_Y - 6, y2: TRACK_Y + 22, class: "dial-middle" }));

  if (target !== undefined) {
    const mark = at(target, "dial-target");
    mark.appendChild(svg("line", { x1: 0, x2: 0, y1: TRACK_Y - 12, y2: bottom }));
    mark.appendChild(svg("text", { x: 0, y: bottom + 14, "text-anchor": anchorFor(target) }, "Target"));
    dial.appendChild(mark);
  }
  if (view.guess !== null) {
    const mark = at(view.guess, "dial-guess");
    mark.appendChild(svg("rect", { x: -3, y: TRACK_Y - 16, width: 6, height: 44, rx: 3 }));
    mark.appendChild(svg("text", { x: 0, y: 14, "text-anchor": anchorFor(view.guess) }, "Team guess"));
    dial.appendChild(mark);
  }
  for (const m of placed) {
    const mark = at(m.value, `dial-marker dial-color-${avatarIndex(m.id)}`);
    const y = MARKER_Y + m.lane * ROW;
    mark.appendChild(svg("rect", { x: -12, y, width: 24, height: 24, rx: 6 }));
    mark.appendChild(svg("text", { x: 0, y: y + 17, "text-anchor": "middle" }, initial(m.name)));
    dial.appendChild(mark);
  }
}

function endLabels(className) {
  const row = el("div", className);
  const left = el("span");
  const right = el("span", "dial-right");
  row.append(left, right);
  return { row, left, right };
}

export function mount(container, { move, announce }) {
  loadStyle("read-the-dial");
  let current = null;
  let key = ""; // the turn and its clue-giver
  let dragged = false; // once touched, the slider is the player's for the turn
  let told = "";
  let drawn = "";

  const top = el("div", "room-status");
  const number = el("span");
  const clock = el("span", "text-mono");
  top.append(number, clock);

  const head = el("div", "dial-head");
  const lead = el("p", "text-muted");
  const clue = el("h3", "dial-clue");
  head.append(lead, clue);

  const ends = endLabels("dial-ends");
  const dial = svg("svg", { width: "100%", overflow: "visible", role: "img", class: "dial" });
  const frame = el("div", "dial-frame");
  frame.appendChild(dial);

  const form = el("form", "stack");
  const label = el("label", "room-label", "Your clue");
  label.htmlFor = "dial-clue-input";
  const input = el("input", "field room-name");
  input.id = "dial-clue-input";
  input.type = "text";
  input.maxLength = 60;
  input.autocomplete = "off";
  const send = el("button", "btn btn-primary room-wide", "Give the clue");
  send.type = "submit";
  form.append(label, input, send);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const text = input.value.trim();
    if (text) move({ turn: current.turn, clue: text });
  });

  const control = el("div", "stack dial-control");
  const sliderEnds = endLabels("dial-ends");
  sliderEnds.row.setAttribute("aria-hidden", "true");
  const slider = el("input", "dial-slider");
  slider.type = "range";
  slider.min = "0";
  slider.max = "100";
  slider.step = "1";
  const mine = el("p", "room-note text-muted text-mono");
  const happy = button("I'm happy with mine", "btn room-wide");
  const sender = throttle((value) => move({ turn: current.turn, marker: value }), SEND_EVERY_MS);
  slider.addEventListener("input", () => {
    dragged = true;
    setText(mine, `Your marker: ${slider.value}`);
    sender.push(Number(slider.value));
  });
  happy.addEventListener("click", () => {
    dragged = true;
    sender.cancel();
    move({ turn: current.turn, marker: Number(slider.value), happy: true });
  });
  control.append(sliderEnds.row, slider, mine, happy);

  const status = el("p", "room-note text-muted");
  const lock = button("Lock in the guess", "btn btn-primary room-wide");
  lock.addEventListener("click", () => {
    sender.flush();
    move({ turn: current.turn, lock: true });
  });
  const next = button("Next", "btn btn-primary room-wide");
  next.addEventListener("click", (event) => event.detail > 1 || move({ turn: current.turn, next: true }));

  const list = el("ul", "row dial-list");

  container.append(top, head, ends.row, frame, form, control, status, lock, next, list);
  const clockdown = countdown(clock);

  return {
    update(view, state) {
      current = view;
      const turnKey = `${view.turn} ${view.clueGiver.id}`;
      if (turnKey !== key) {
        key = turnKey;
        dragged = false;
        input.value = "";
        sender.cancel();
      }
      const guessing = view.phase === "guess";
      const guesser = view.role === "guesser";
      if (!guessing) sender.cancel();

      setText(number, `Turn ${view.turn} of ${view.total}`);
      clockdown.set(view.secondsLeft);
      setText(lead, leadText(view));
      setText(clue, view.clue ?? "");
      clue.hidden = !view.clue;
      for (const pair of [ends, sliderEnds]) {
        setText(pair.left, view.pair[0]);
        setText(pair.right, view.pair[1]);
      }

      // Redraw only when the dial itself changed.
      const picture = JSON.stringify([view.pair, view.target, view.guess, view.markers]);
      if (picture !== drawn) {
        drawDial(dial, view);
        drawn = picture;
      }

      form.hidden = view.phase !== "clue" || view.role !== "giver";
      control.hidden = !guessing || !guesser;
      const own = view.markers.find((m) => m.id === state.you.id);
      if (!dragged) slider.value = String(own?.value ?? 50);
      slider.setAttribute("aria-label", `Your marker: 0 is ${view.pair[0]}, 100 is ${view.pair[1]}`);
      setText(mine, `Your marker: ${slider.value}`);
      happy.setAttribute("aria-pressed", String(Boolean(own?.happy)));
      setText(happy, own?.happy ? "Ready. Move to change your mind" : "I'm happy with mine");

      setText(status, statusText(view));
      lock.hidden = !guessing || !guesser;
      lock.disabled = view.markers.length === 0;
      next.hidden = view.phase !== "reveal" || view.role === "watcher";
      setText(next, view.turn === view.total ? "Finish" : "Next turn");

      list.hidden = view.markers.length === 0;
      list.textContent = "";
      for (const m of view.markers) {
        const item = el("li", "dial-entry");
        item.append(playerChip(state, m.id, m.name), el("span", "text-mono", `${m.value}${m.happy ? " ✓ ready" : ""}`));
        list.appendChild(item);
      }

      const news = newsText(view);
      if (news !== told) announce(news);
      told = news;
    },
    destroy() {
      clockdown.stop();
      sender.cancel();
    },
  };
}
