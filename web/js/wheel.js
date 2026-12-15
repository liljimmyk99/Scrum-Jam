// The "Pick for us" wheel: wires the DOM to wheel-logic.js. /wheel.html#room
// opens on the room games.
import { cards } from "./hub-logic.js";
import { loadCatalog } from "./shared/catalog.js";
import { createModeToggle } from "./shared/mode-toggle.js";
import { WHEEL, pickIndex, sliceColor, sliceLabel, slicePath, targetRotation, wheelLabel } from "./wheel-logic.js";

const $ = (id) => document.getElementById(id);
const SPIN_MS = 4100; // a little over the CSS transition
const SVG = "http://www.w3.org/2000/svg";
const MESSAGES = {
  loading: "Loading games…",
  failed: "Could not load the list of games. Reload to try again.",
  solo: "There are no shared-screen games right now.",
  room: "There are no room games right now. Switch to Solve together to spin.",
};
const HINTS = {
  solo: "Switch the list at the top to spin for a room game instead.",
  room: "Switch the list at the top to spin for a shared-screen game instead.",
};

let catalog = null;
let games = []; // the cards on the wheel
let rotation = 0;
let spinning = false;

const toggle = createModeToggle($("mode-toggle"), show);
const spinButton = $("spin");
const reducedMotion = window.matchMedia("(prefers-reduced-motion: reduce)");

function svg(name, attributes) {
  const node = document.createElementNS(SVG, name);
  for (const [key, value] of Object.entries(attributes)) node.setAttribute(key, String(value));
  return node;
}

function draw() {
  const disc = $("disc");
  disc.textContent = "";
  const { center, radius } = WHEEL;
  games.forEach(({ name, color }, i) => {
    disc.appendChild(svg("path", { d: slicePath(i, games.length), class: `wheel-slice wheel-fill-${color}` }));
    const { text, size, rotate } = sliceLabel(name, i, games.length);
    const label = svg("text", {
      x: center + radius - 12,
      y: center,
      transform: `rotate(${rotate} ${center} ${center})`,
      "font-size": size,
      class: "wheel-name",
    });
    label.textContent = text;
    disc.appendChild(label);
  });
  disc.appendChild(svg("circle", { cx: center, cy: center, r: radius + 3, class: "wheel-rim" }));
  $("wheel").setAttribute("aria-label", wheelLabel(games.map((g) => g.name)));
}

// The panel beside the wheel: "intro", "spinning", "result" or "none".
function panel(state) {
  $("intro").hidden = state !== "intro";
  $("spinning").hidden = state !== "spinning";
  $("result").hidden = state !== "result";
}

function setBusy(busy) {
  spinning = busy;
  // aria-disabled, not disabled, so the button keeps keyboard focus.
  spinButton.setAttribute("aria-disabled", String(busy));
  spinButton.setAttribute("aria-label", busy ? "Spinning" : "Spin the wheel");
  spinButton.textContent = busy ? "…" : "Spin";
  for (const button of $("mode-toggle").querySelectorAll("button")) button.disabled = busy;
}

function show(mode) {
  history.replaceState(null, "", mode === "room" ? "#room" : location.pathname);
  const list = catalog?.[mode];
  games = cards(list || [], mode).map((game, i) => ({ ...game, color: sliceColor(i) }));
  let message = "";
  if (!catalog) message = MESSAGES.loading;
  else if (!list) message = MESSAGES.failed;
  else if (list.length === 0) message = MESSAGES[mode];
  $("wheel-status").textContent = message;
  $("announce").textContent = "";
  $("stage").hidden = games.length === 0;
  $("hint").textContent = games.length ? HINTS[mode] : "";
  panel(games.length ? "intro" : "none");
  if (games.length) draw();
}

function land({ name, blurb, color, href }) {
  setBusy(false);
  $("swatch").className = `wheel-swatch wheel-swatch-${color}`;
  $("picked-name").textContent = name;
  $("picked-blurb").textContent = blurb;
  $("play").href = href;
  // Starts with the visible text, so voice control can find it.
  $("play").setAttribute("aria-label", `Play it: ${name}`);
  panel("result");
  $("announce").textContent = `Today you are playing ${name}. ${blurb}`;
  $("result").scrollIntoView({ block: "nearest" });
}

function spin() {
  if (spinning || games.length === 0) return;
  const index = pickIndex(games.length);
  const picked = games[index];
  // "Spin again" is about to be hidden; do not let focus fall to the page.
  if (document.activeElement === $("again")) spinButton.focus();
  setBusy(true);
  panel("spinning");
  $("announce").textContent = "Spinning.";
  rotation = targetRotation(rotation, index, games.length);
  $("disc").style.transform = `rotate(${rotation}deg)`;
  // A timer, not transitionend: that may never fire in a hidden tab.
  if (reducedMotion.matches) land(picked);
  else setTimeout(() => land(picked), SPIN_MS);
}

spinButton.addEventListener("click", spin);
$("again").addEventListener("click", spin);

async function start() {
  toggle.select(location.hash === "#room" ? "room" : "solo");
  catalog = await loadCatalog();
  toggle.setCounts({ solo: catalog.solo?.length ?? null, room: catalog.room?.length ?? null });
  show(toggle.selected());
}

start();
