// Guess the Word page: wires the DOM to the pure logic in gtw-state.js.
// `?date=YYYY-MM-DD` plays that past day's puzzle instead of today's.
import { ARCHIVE_MESSAGES, datedShare, pickDate, tagText } from "./archive-logic.js";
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
  isOver,
  keyName,
  keyStates,
  newGame,
  nextAttempt,
  typeLetter,
} from "./gtw-state.js";
import { recordResult } from "./shared/record.js";
import { buildKeyboard, onKey, wireCopy, wireHelp, wireTimer, keepFocus } from "./shared/widgets.js";

const $ = (id) => document.getElementById(id);
const boardEl = $("board");
const keyboardEl = $("keyboard");
const errorEl = $("error");
const statusEl = $("status");

const KEY_ROWS = ["QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"];

const storage = getStorage();
let game = null;
let day = { date: null, archive: false };
let current = "";
let timer = null;
let busy = false;
let tiles = []; // tiles[row][col]
let rowEls = [];
let keyEls = new Map();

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
      tile.className = "tile marked gtw-tile";
      tile.setAttribute("role", "cell");
      rowEl.appendChild(tile);
      cells.push(tile);
    }
    boardEl.appendChild(rowEl);
    tiles.push(cells);
    rowEls.push(rowEl);
  }
}

function keyboardRows() {
  const rows = KEY_ROWS.map((letters) => [...letters]);
  rows[2].unshift({ label: "Enter", value: "ENTER", name: "Enter", wide: true });
  rows[2].push({ label: "⌫", value: "BACKSPACE", name: "Backspace", wide: true });
  return rows;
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
  for (const [letter, key] of keyEls) {
    if (letter.length !== 1) continue;
    setState(key, best[letter] || null);
    key.setAttribute("aria-label", keyName(letter, best[letter]));
  }
  renderEnding();
  const lock = over || !game.date;
  for (const el of keyEls.values()) el.disabled = lock;
}

function showError(msg) {
  errorEl.textContent = msg;
}

function announce(msg) {
  statusEl.textContent = msg;
}

/* ---------- ending ---------- */

const endingEl = $("ending");

function renderEnding() {
  const over = isOver(game);
  endingEl.hidden = !over;
  if (over) $("ending-title").textContent = endingHeadline(game);
}

/* ---------- input ---------- */

function locked() {
  return isOver(game) || busy || !game.date;
}

function pressLetter(ch) {
  if (locked()) return;
  showError("");
  timer.start();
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
    if (isOver(game)) timer.stop();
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

// Team history: sent on finishing and again on restoring a finished game
// (the server keeps the first; a send that failed gets another try).
function record() {
  recordResult("guess-the-word", game.date, { solved: game.status === "won", score: game.rows.length }, $("streak"));
}

// Called after a scored guess.
function onGameChanged() {
  if (isOver(game)) {
    announce(endingHeadline(game) + ".");
    renderEnding();
    $("ending-title").focus();
    record();
  }
}

function handleKey(value) {
  if (value === "ENTER") pressEnter();
  else if (value === "BACKSPACE") pressBackspace();
  else pressLetter(value);
}

function onPhysicalKey(key) {
  if (key === "Enter") pressEnter();
  else if (key === "Backspace") pressBackspace();
  else if (/^[a-zA-Z]$/.test(key)) pressLetter(key);
  else return false;
  return true;
}

/* ---------- start ---------- */

async function init() {
  buildBoard();
  keyEls = buildKeyboard($("keyboard"), keyboardRows(), handleKey);
  wireHelp($("help"), $("help-toggle"), $("help-close"));
  wireCopy($("copy-result"), $("copied"), $("share-text"), () => datedShare(shareText(game), day));
  timer = wireTimer($("timer-toggle"), $("timer-label"), $("timer"));
  keepFocus($("help-toggle"));
  keepFocus($("timer-toggle"));
  onKey(onPhysicalKey);

  game = newGame("");
  render();
  let picked = day;
  try {
    picked = pickDate(window.location.search, await fetchToday());
    if (picked.error) throw new ApiError(picked.error);
    day = picked;
    $("game-tag").textContent = tagText(day);
    await fetchInfo(day.date); // confirms a puzzle exists for that day
    game = loadGame(storage, day.date) || newGame(day.date);
  } catch (err) {
    game = newGame("");
    const code = err instanceof ApiError ? err.code : "network";
    const archive = picked.error || picked.archive;
    showError((archive && ARCHIVE_MESSAGES[code]) || errorMessage(code));
    return;
  }
  render();
  if (isOver(game)) record();
  if (game.rows.length > 0) {
    announce(
      isOver(game)
        ? `${endingHeadline(game)}. You already played ${day.archive ? "this day" : "today"}.`
        : `Restored ${game.rows.length} earlier guess${game.rows.length === 1 ? "" : "es"}.`,
    );
  }
}

init();
