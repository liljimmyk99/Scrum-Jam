// The boards of Race mode, one per raceable game. Each is built once and
// patched with the player's own part of the view (view.you), which the server
// scored with the game's own rules: a board never checks an answer itself.
//
//   const b = makeBoard(container, { game, board, play });
//   b.update(you, over);   // you is undefined for watchers
import { describeRow as describeEquation, display } from "../guess-the-equation-logic.js";
import { GROUP_SIZE, remaining, toggle } from "../group-the-words-logic.js";
import { describeRow as describeWord } from "../gtw-state.js";
import { button, el } from "../shared/widgets.js";
import { setText } from "./common.js";
import { cleanGuess, groupsNote, tileRows } from "./race-logic.js";

const HINTS = {
  "guess-the-word": "Enter a five-letter word.",
  "guess-the-equation": "Enter 8 characters: digits, + - × ÷ and one =.",
};

/** Guess the Word and Guess the Equation: rows of scored tiles and a text box. */
function tileBoard(container, { game, board, play }) {
  const length = board.length;
  const tries = board.maxAttempts ?? board.tries;
  const show = game === "guess-the-equation" ? display : (t) => t;
  const describe = game === "guess-the-equation"
    ? (i, row) => describeEquation(i, row.text, row.results)
    : (i, row) => describeWord(i, { guess: row.text, result: row.results });

  const grid = el("div", `race-tiles race-tiles-${length}`);
  grid.setAttribute("aria-hidden", "true"); // the list below says the same
  const cells = [];
  for (let r = 0; r < tries; r++) {
    const row = el("div", "race-tile-row");
    const tiles = [];
    for (let c = 0; c < length; c++) {
      const tile = el("span", "tile race-tile");
      row.appendChild(tile);
      tiles.push(tile);
    }
    grid.appendChild(row);
    cells.push(tiles);
  }
  const spoken = el("ol", "sr-only");
  spoken.setAttribute("aria-label", "Your guesses");

  const form = el("form", "row race-guess");
  const id = `race-guess-${game}`;
  const label = el("label", "sr-only", "Your guess");
  label.htmlFor = id;
  const input = el("input", "field text-mono");
  input.id = id;
  input.autocomplete = "off";
  input.autocapitalize = "characters";
  input.spellcheck = false;
  input.maxLength = length + 4;
  const submit = el("button", "btn btn-primary", "Guess");
  submit.type = "submit";
  form.append(label, input, submit);
  const hint = el("p", "text-muted race-hint");
  hint.setAttribute("role", "status");
  container.append(grid, spoken, form, hint);

  let sent = -1; // how many guesses we had when we last sent one
  let count = 0;
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const guess = cleanGuess(game, input.value);
    if (!guess) {
      setText(hint, HINTS[game]);
      return;
    }
    setText(hint, "");
    sent = count;
    play(guess);
  });

  return {
    update(you, over) {
      const rows = tileRows(you);
      count = rows.length;
      cells.forEach((tiles, r) => {
        const row = rows[r];
        const chars = row ? [...show(row.text)] : [];
        tiles.forEach((tile, c) => {
          setText(tile, chars[c] ?? "");
          const state = row?.results[c];
          tile.className = state ? `tile race-tile marked tile-${state}` : "tile race-tile";
        });
      });
      spoken.textContent = "";
      rows.forEach((row, i) => spoken.appendChild(el("li", "", describe(i, row))));
      if (sent >= 0 && count > sent) {
        input.value = ""; // accepted
        sent = -1;
      }
      form.hidden = !you;
      const closed = !you || over || you.status !== "playing";
      input.disabled = submit.disabled = closed;
    },
  };
}

/** Group the Words: pick four, submit; found sets show above the words. */
function groupBoard(container, { board, play }) {
  const found = el("div", "stack race-found");
  const words = el("div", "race-words");
  words.setAttribute("role", "group");
  words.setAttribute("aria-label", "Words");
  const controls = el("div", "row");
  const submit = button("Submit", "btn btn-primary");
  const clear = button("Deselect all");
  controls.append(submit, clear);
  const left = el("p", "text-muted");
  left.setAttribute("role", "status");
  container.append(found, words, controls, left);

  let picked = [];
  let latest = null;
  let open = false;
  let sent = -1;
  const buttons = new Map();

  const draw = () => {
    const reply = latest?.reply ?? null;
    const shown = reply && reply.status !== "playing" && reply.groups ? reply.groups : reply?.solved ?? [];
    found.textContent = "";
    for (const g of shown) {
      const row = el("div", `race-set race-set-${g.index}`);
      row.append(el("div", "race-set-name", g.name), el("div", "", g.words.join(", ")));
      found.appendChild(row);
    }
    const finished = reply !== null && reply.status !== "playing"; // every set is shown above
    const rest = new Set(finished ? [] : remaining(board.words, reply));
    picked = picked.filter((w) => rest.has(w));
    for (const [word, b] of buttons) {
      b.hidden = !rest.has(word);
      b.setAttribute("aria-pressed", String(picked.includes(word)));
      b.disabled = !open;
    }
    words.hidden = rest.size === 0;
    submit.disabled = !open || picked.length !== GROUP_SIZE;
    clear.disabled = !open || picked.length === 0;
    controls.hidden = !latest || finished;
    setText(left, latest ? groupsNote(reply, board.mistakes) : "");
  };

  for (const word of board.words) {
    const b = button(word, "btn race-word");
    b.addEventListener("click", () => {
      picked = toggle(picked, word);
      draw();
    });
    buttons.set(word, b);
    words.appendChild(b);
  }
  submit.addEventListener("click", () => {
    if (picked.length !== GROUP_SIZE) return;
    sent = latest.actions.length;
    play([...picked]);
  });
  clear.addEventListener("click", () => {
    picked = [];
    draw();
  });

  return {
    update(you, over) {
      latest = you ?? null;
      open = Boolean(you) && !over && you.status === "playing";
      if (sent >= 0 && you && you.actions.length > sent) {
        picked = []; // accepted
        sent = -1;
      }
      draw();
    },
  };
}

const BOARDS = {
  "guess-the-word": tileBoard,
  "guess-the-equation": tileBoard,
  "group-the-words": groupBoard,
};

/** The board for `game`, or null if this page cannot show it. */
export function makeBoard(container, options) {
  const make = BOARDS[options.game];
  return make ? make(container, options) : null;
}
