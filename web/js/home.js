// The landing page: wires the DOM to hub-logic.js.
import { getStorage, loadGame } from "./gtw-storage.js";
import { browseText, cards, countText, exampleResult, heroLabel, heroRows } from "./hub-logic.js";
import { hubStreakText } from "./history-logic.js";
import { fetchHistory, fetchToday } from "./shared/api.js";
import { loadCatalog } from "./shared/catalog.js";
import { createModeToggle } from "./shared/mode-toggle.js";

const $ = (id) => document.getElementById(id);
const LOAD_ERROR = "Could not load the list of games. Reload to try again.";

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

/* ---------- hero board ---------- */

function renderBoard(game) {
  const board = $("hero-board");
  board.textContent = "";
  for (const row of heroRows(game)) {
    const rowEl = el("span", "hub-board-row");
    for (const { letter, state } of row) {
      const tile = el("span", "tile marked hub-tile", letter);
      tile.classList.add(state ? `tile-${state}` : "is-empty");
      rowEl.appendChild(tile);
    }
    board.appendChild(rowEl);
  }
  board.setAttribute("aria-label", heroLabel(game));
}

// Only what this browser already saved; before that (or on failure) it is empty.
async function showProgress() {
  try {
    renderBoard(loadGame(getStorage(), await fetchToday()));
  } catch {
    // the empty board still links to the game
  }
}

/* ---------- team streak ---------- */

// History is off unless the server has DATA_DIR; then both stay hidden.
async function showStreak() {
  let text = null;
  try {
    text = hubStreakText(await fetchHistory());
  } catch {
    // hidden
  }
  $("team-streak").textContent = text || "";
  $("team-streak").hidden = text === null;
  $("history-link").hidden = text === null;
}

/* ---------- game list ---------- */

let catalog = null;
const grid = $("game-grid");
const toggle = createModeToggle($("mode-toggle"), renderGames);

function card({ name, blurb, tag, color, href, playLabel }) {
  const item = el("li", "card hub-card");

  const title = el("div", "hub-card-title");
  const dot = el("span", `hub-dot hub-dot-${color}`);
  dot.setAttribute("aria-hidden", "true");
  title.append(dot, el("h3", "", name));

  const foot = el("div", "hub-card-foot");
  const play = el("a", "hub-play", "Play →");
  play.href = href;
  play.setAttribute("aria-label", playLabel);
  foot.append(el("span", "hub-tag", tag), play);

  item.append(title, el("p", "text-muted hub-blurb", blurb), foot);
  return item;
}

function renderGames(mode) {
  // The wheel opens on the same list.
  $("pick").href = mode === "room" ? "/wheel.html#room" : "/wheel.html";
  if (!catalog) return;
  const games = catalog[mode];
  grid.textContent = "";
  $("games-status").textContent = games ? "" : LOAD_ERROR;
  for (const data of cards(games || [], mode)) grid.appendChild(card(data));
}

async function showGames() {
  catalog = await loadCatalog();
  const counts = { solo: catalog.solo?.length ?? null, room: catalog.room?.length ?? null };
  toggle.setCounts(counts);
  $("browse").textContent = browseText(counts);
  $("solo-count").textContent = countText(counts.solo);
  $("room-count").textContent = countText(counts.room);
  // No room games at all: drop everything about rooms.
  if (counts.room === 0) {
    for (const node of document.querySelectorAll("[data-needs-rooms]")) node.hidden = true;
    toggle.select("solo");
  } else {
    renderGames(toggle.selected());
  }
}

/* ---------- start ---------- */

// The link itself scrolls to the list; this picks the tab.
$("start-room").addEventListener("click", () => toggle.select("room"));
$("example-result").textContent = exampleResult();
renderBoard(null);
showProgress();
// Coming back with the Back button may restore an old board.
window.addEventListener("pageshow", (event) => {
  if (event.persisted) {
    showProgress();
    showStreak();
  }
});
showStreak();
showGames();
