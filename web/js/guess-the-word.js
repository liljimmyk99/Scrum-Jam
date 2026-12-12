// Guess the Word page: wires the DOM to the pure logic in gtw-state.js.
import { endingHeadline, shareText } from "./gtw-share.js";
import { getStorage, loadGame, saveGame } from "./gtw-storage.js";
import { fetchInfo, fetchToday, postGuess, ApiError } from "./gtw-api.js";
import {
  MAX_ATTEMPTS,
  WORD_LENGTH,
  applyGuess,
  backspace,
  describeRow,
  errorMessage,
  formatElapsed,
  isOver,
  keyStates,
  newGame,
  nextAttempt,
  typeLetter,
} from "./gtw-state.js";

const $ = (id) => document.getElementById(id);
const boardEl = $("board");
const keyboardEl = $("keyboard");
const errorEl = $("error");
const statusEl = $("status");

const KEY_ROWS = ["QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"];

const storage = getStorage();
let game = null;
let current = "";
let busy = false;
let tiles = []; // tiles[row][col]
let rowEls = [];
const keyEls = {};

/* ---------- build ---------- */

function buildBoard() {
  boardEl.textContent = "";
  tiles = [];
  rowEls = [];
  for (let r = 0; r < MAX_ATTEMPTS; r++) {
    const rowEl = document.createElement("div");
    rowEl.className = "gtw-row";
    rowEl.setAttribute("role", "row");
    const cells = [];
    for (let c = 0; c < WORD_LENGTH; c++) {
      const tile = document.createElement("div");
      tile.className = "tile gtw-tile";
      tile.setAttribute("role", "gridcell");
      rowEl.appendChild(tile);
      cells.push(tile);
    }
    boardEl.appendChild(rowEl);
    tiles.push(cells);
    rowEls.push(rowEl);
  }
}

function makeKey(label, value, wide) {
  const b = document.createElement("button");
  b.type = "button";
  b.className = "btn gtw-key" + (wide ? " gtw-key-wide" : "");
  b.dataset.key = value;
  b.textContent = label;
  if (value === "ENTER") b.setAttribute("aria-label", "Enter");
  else if (value === "BACKSPACE") b.setAttribute("aria-label", "Backspace");
  else b.setAttribute("aria-label", value);
  keyEls[value] = b;
  return b;
}

function buildKeyboard() {
  keyboardEl.textContent = "";
  KEY_ROWS.forEach((letters, i) => {
    const row = document.createElement("div");
    row.className = "gtw-keys";
    if (i === 2) row.appendChild(makeKey("Enter", "ENTER", true));
    for (const ch of letters) row.appendChild(makeKey(ch, ch, false));
    if (i === 2) row.appendChild(makeKey("⌫", "BACKSPACE", true));
    keyboardEl.appendChild(row);
  });
}

/* ---------- render ---------- */

const STATE_CLASSES = ["tile-correct", "tile-present", "tile-absent"];

function setState(el, state) {
  for (const cls of STATE_CLASSES) el.classList.remove(cls);
  if (state) el.classList.add("tile-" + state);
}

function render() {
  const over = isOver(game);
  const activeRow = game.rows.length;
  for (let r = 0; r < MAX_ATTEMPTS; r++) {
    rowEls[r].classList.toggle("is-active", !over && r === activeRow);
    for (let c = 0; c < WORD_LENGTH; c++) {
      const tile = tiles[r][c];
      let letter = "";
      let state = null;
      if (r < game.rows.length) {
        letter = game.rows[r].guess[c];
        state = game.rows[r].result[c];
      } else if (r === activeRow && !over) {
        letter = current[c] || "";
      }
      tile.textContent = letter;
      tile.classList.toggle("is-filled", letter !== "" && !state);
      setState(tile, state);
      tile.setAttribute(
        "aria-label",
        letter ? `${letter}, ${state || "not yet checked"}` : "empty",
      );
    }
  }
  const best = keyStates(game);
  for (const letter of Object.keys(keyEls)) {
    if (letter.length === 1) setState(keyEls[letter], best[letter] || null);
  }
  renderEnding();
  const lock = over || !game.date;
  for (const el of Object.values(keyEls)) el.disabled = lock;
}

function showError(msg) {
  errorEl.textContent = msg;
}

function announce(msg) {
  statusEl.textContent = msg;
}

/* ---------- ending ---------- */

const endingEl = $("ending");
const copiedEl = $("copied");
const shareEl = $("share-text");
let copiedTimer = null;

function renderEnding() {
  const over = isOver(game);
  endingEl.hidden = !over;
  if (over) $("ending-title").textContent = endingHeadline(game);
}

async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    // Fall back below (insecure context, permission denied, old browser).
  }
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.className = "gtw-sr";
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch {
    ok = false;
  }
  ta.remove();
  return ok;
}

async function onCopy() {
  const text = shareText(game);
  const ok = await copyText(text);
  copiedEl.textContent = ok ? "Copied" : "Could not copy. Select the text below.";
  // Show the result itself when it could not be copied for the player.
  shareEl.textContent = ok ? "" : text;
  shareEl.hidden = ok;
  clearTimeout(copiedTimer);
  copiedTimer = setTimeout(() => {
    copiedEl.textContent = "";
  }, 3000);
}

/* ---------- input ---------- */

function locked() {
  return isOver(game) || busy || !game.date;
}

function pressLetter(ch) {
  if (locked()) return;
  showError("");
  startTimer();
  current = typeLetter(current, ch);
  render();
}

function pressBackspace() {
  if (locked()) return;
  showError("");
  current = backspace(current);
  render();
}

async function pressEnter() {
  if (locked()) return;
  if (current.length < WORD_LENGTH) {
    showError("Not enough letters.");
    return;
  }
  busy = true;
  showError("");
  render();
  const guess = current;
  try {
    const reply = await postGuess(game.date, guess, nextAttempt(game));
    game = applyGuess(game, guess, reply);
    current = "";
    announce(describeRow(game.rows.length - 1, game.rows[game.rows.length - 1]));
    if (isOver(game)) stopTimer();
    saveGame(storage, game);
    onGameChanged();
  } catch (err) {
    // The row stays editable.
    showError(errorMessage(err instanceof ApiError ? err.code : "network"));
  } finally {
    busy = false;
    render();
  }
}

// Hook for later features (ending panel, saving). Called after a scored guess.
function onGameChanged() {
  if (isOver(game)) {
    announce(endingHeadline(game) + ".");
    renderEnding();
    $("ending-title").focus();
  }
}

function handleKey(value) {
  if (value === "ENTER") pressEnter();
  else if (value === "BACKSPACE") pressBackspace();
  else pressLetter(value);
}

function onKeydown(e) {
  if (e.key === "Escape") {
    closeHelp();
    return;
  }
  if (e.ctrlKey || e.metaKey || e.altKey) return;
  const t = e.target;
  const onControl = t instanceof HTMLElement && (t.tagName === "BUTTON" || t.tagName === "A");
  if (e.key === "Enter") {
    // A focused button or link handles Enter itself via click.
    if (!onControl) {
      e.preventDefault();
      pressEnter();
    }
  } else if (e.key === "Backspace") {
    e.preventDefault();
    if (onControl) t.blur(); // typing again: the next Enter submits
    pressBackspace();
  } else if (/^[a-zA-Z]$/.test(e.key)) {
    e.preventDefault();
    if (onControl) t.blur(); // typing again: the next Enter submits
    pressLetter(e.key);
  }
}

/* ---------- help panel ---------- */

const helpEl = $("help");
const helpToggle = $("help-toggle");

function setHelp(open) {
  helpEl.hidden = !open;
  helpToggle.setAttribute("aria-expanded", String(open));
}

function closeHelp() {
  if (!helpEl.hidden) {
    setHelp(false);
    helpToggle.focus();
  }
}

/* ---------- timer (optional, off by default) ---------- */

const timerToggle = $("timer-toggle");
const timerEl = $("timer");
let timerOn = false;
let timerStart = null;
let timerHandle = null;

function tickTimer() {
  timerEl.textContent = formatElapsed(timerStart === null ? 0 : (Date.now() - timerStart) / 1000);
}

function startTimer() {
  if (timerStart !== null) return;
  timerStart = Date.now();
  timerHandle = setInterval(tickTimer, 1000);
  tickTimer();
}

function stopTimer() {
  if (timerHandle !== null) clearInterval(timerHandle);
  timerHandle = null;
  if (timerStart !== null) tickTimer();
}

function setTimerVisible(on) {
  timerOn = on;
  timerToggle.setAttribute("aria-pressed", String(on));
  $("timer-label").textContent = on ? "on" : "off";
  timerEl.hidden = !on;
}

/* ---------- start ---------- */

async function init() {
  buildBoard();
  buildKeyboard();
  helpToggle.addEventListener("click", () => setHelp(helpEl.hidden));
  $("help-close").addEventListener("click", closeHelp);
  $("copy-result").addEventListener("click", onCopy);
  timerToggle.addEventListener("click", () => setTimerVisible(!timerOn));
  keyboardEl.addEventListener("click", (e) => {
    const b = e.target instanceof Element ? e.target.closest("button[data-key]") : null;
    if (b) handleKey(b.dataset.key);
  });
  document.addEventListener("keydown", onKeydown);
  // A mouse click or tap must not leave focus on these buttons, or a following
  // Enter would press the button again instead of submitting the guess.
  // Tab focus is unaffected.
  for (const id of ["keyboard", "help-toggle", "timer-toggle"]) {
    $(id).addEventListener("mousedown", (e) => e.preventDefault());
  }

  game = newGame("");
  render();
  try {
    const date = await fetchToday();
    await fetchInfo(date); // confirms a puzzle exists for today
    game = loadGame(storage, date) || newGame(date);
  } catch (err) {
    game = newGame("");
    showError(errorMessage(err instanceof ApiError ? err.code : "network"));
    return;
  }
  render();
  if (game.rows.length > 0) {
    announce(
      isOver(game)
        ? `${endingHeadline(game)}. You already played today.`
        : `Restored ${game.rows.length} earlier guess${game.rows.length === 1 ? "" : "es"}.`,
    );
  }
}

init();
