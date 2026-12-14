// The daily game boards of Race and Team vote, one per game, and the host's
// choices in the lobby. A board is built once and patched with a board state,
// {actions, reply, status}, which the server scored with the game's own rules:
// a board never checks an answer itself. In a race it is the player's own
// (view.you); in a vote it is the team's (view.team).
//
//   const b = makeBoard(container, { game, board, play, verb });
//   b.update(state, { player, open });  // player: show the controls;
//                                       // open: let them be used
import { request } from "../shared/api.js";
import { describeRow as describeEquation, display } from "../guess-the-equation-logic.js";
import { GROUP_SIZE, remaining, toggle } from "../group-the-words-logic.js";
import { describeRow as describeWord } from "../gtw-state.js";
import { button, el } from "../shared/widgets.js";
import { loadStyle, setText } from "./common.js";
import { cleanGuess, dayChoices, groupsNote, tileRows } from "./daily-logic.js";

const HINTS = {
  "guess-the-word": "Enter a five-letter word.",
  "guess-the-equation": "Enter 8 characters: digits, + - × ÷ and one =.",
};

/** Guess the Word and Guess the Equation: rows of scored tiles and a text box. */
function tileBoard(container, { game, board, play, verb, rowsLabel }) {
  const length = board.length;
  const tries = board.maxAttempts ?? board.tries;
  const show = game === "guess-the-equation" ? display : (t) => t;
  const describe = game === "guess-the-equation"
    ? (i, row) => describeEquation(i, row.text, row.results)
    : (i, row) => describeWord(i, { guess: row.text, result: row.results });

  const grid = el("div", `daily-tiles daily-tiles-${length}`);
  grid.setAttribute("aria-hidden", "true"); // the list below says the same
  const cells = [];
  for (let r = 0; r < tries; r++) {
    const row = el("div", "daily-tile-row");
    const tiles = [];
    for (let c = 0; c < length; c++) {
      const tile = el("span", "tile daily-tile");
      row.appendChild(tile);
      tiles.push(tile);
    }
    grid.appendChild(row);
    cells.push(tiles);
  }
  const spoken = el("ol", "sr-only");
  spoken.setAttribute("aria-label", rowsLabel);

  const form = el("form", "row daily-guess");
  const id = `daily-guess-${game}`;
  const label = el("label", "sr-only", "Your guess");
  label.htmlFor = id;
  const input = el("input", "field text-mono");
  input.id = id;
  input.autocomplete = "off";
  input.autocapitalize = "characters";
  input.spellcheck = false;
  input.maxLength = length + 4;
  const submit = el("button", "btn btn-primary", verb);
  submit.type = "submit";
  form.append(label, input, submit);
  const hint = el("p", "text-muted daily-hint");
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
    update(state, { player, open }) {
      const rows = tileRows(state);
      count = rows.length;
      cells.forEach((tiles, r) => {
        const row = rows[r];
        const chars = row ? [...show(row.text)] : [];
        tiles.forEach((tile, c) => {
          setText(tile, chars[c] ?? "");
          const mark = row?.results[c];
          tile.className = mark ? `tile daily-tile marked tile-${mark}` : "tile daily-tile";
        });
      });
      spoken.textContent = "";
      rows.forEach((row, i) => spoken.appendChild(el("li", "", describe(i, row))));
      if (sent >= 0 && count > sent) {
        input.value = ""; // accepted
        sent = -1;
      }
      form.hidden = !player;
      input.disabled = submit.disabled = !open;
    },
  };
}

/** Group the Words: pick four, submit; found sets show above the words. */
function groupBoard(container, { board, play, verb }) {
  const found = el("div", "stack daily-found");
  const words = el("div", "daily-words");
  words.setAttribute("role", "group");
  words.setAttribute("aria-label", "Words");
  const controls = el("div", "row");
  const submit = button(verb, "btn btn-primary");
  const clear = button("Deselect all");
  controls.append(submit, clear);
  const left = el("p", "text-muted");
  left.setAttribute("role", "status");
  container.append(found, words, controls, left);

  let picked = [];
  let latest = null;
  let open = false;
  let player = false;
  let sent = -1;
  const buttons = new Map();

  const draw = () => {
    const reply = latest?.reply ?? null;
    const shown = reply && reply.status !== "playing" && reply.groups ? reply.groups : reply?.solved ?? [];
    found.textContent = "";
    for (const g of shown) {
      const row = el("div", `daily-set daily-set-${g.index}`);
      row.append(el("div", "daily-set-name", g.name), el("div", "", g.words.join(", ")));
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
    controls.hidden = !player || finished;
    setText(left, latest || player ? groupsNote(reply, board.mistakes) : "");
  };

  for (const word of board.words) {
    const b = button(word, "btn daily-word");
    b.addEventListener("click", () => {
      picked = toggle(picked, word);
      draw();
    });
    buttons.set(word, b);
    words.appendChild(b);
  }
  submit.addEventListener("click", () => {
    if (picked.length !== GROUP_SIZE) return;
    sent = latest?.actions.length ?? 0;
    play([...picked]);
  });
  clear.addEventListener("click", () => {
    picked = [];
    draw();
  });

  return {
    update(state, status) {
      latest = state ?? null;
      ({ open, player } = status);
      if (sent >= 0 && (state?.actions.length ?? 0) > sent) {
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

/**
 * The board for `game`, or null if this page cannot show it. `verb` is the
 * submit button's text (default "Guess"); `rowsLabel` names the guesses for
 * screen readers (default "Your guesses").
 */
export function makeBoard(container, options) {
  loadStyle("daily");
  const make = BOARDS[options.game];
  return make ? make(container, { verb: "Guess", rowsLabel: "Your guesses", ...options }) : null;
}

function select(labelText, id) {
  const wrap = el("div", "stack daily-choice");
  const label = el("label", "", labelText);
  label.htmlFor = id;
  const box = el("select", "field");
  box.id = id;
  wrap.append(label, box);
  return { wrap, box };
}

function fill(box, choices, value) {
  box.textContent = "";
  for (const c of choices) {
    const option = el("option", "", c.label);
    option.value = c.value;
    box.appendChild(option);
  }
  box.value = choices.some((c) => c.value === value) ? value : choices[0]?.value ?? "";
}

/**
 * The host's choices in the lobby: the daily game (from setup.games), the day
 * (today, or a past day from the archive) and a time, whose choices are
 * [{value, label}]. Returns {game(), date(), time()}.
 */
export function hostChoices(container, setup, { prefix, timeLabel, times, time }) {
  loadStyle("daily");
  const game = select("Daily game", `${prefix}-game`);
  const day = select("Puzzle", `${prefix}-day`);
  const clock = select(timeLabel, `${prefix}-time`);
  const note = el("p", "text-muted", "Past days come from the archive. The answer is shown to everyone at the end.");
  container.append(game.wrap, day.wrap, clock.wrap, note);

  fill(game.box, setup.games.map((g) => ({ value: g.slug, label: g.title })), setup.games[0]?.slug);
  fill(clock.box, times, String(time));
  let archive = null;
  const days = () => fill(day.box, dayChoices(archive, game.box.value), day.box.value);
  days();
  game.box.addEventListener("change", days);
  request("/api/archive")
    .then((body) => {
      archive = body;
      days();
    })
    .catch(() => {}); // today only

  return { game: () => game.box.value, date: () => day.box.value, time: () => Number(clock.box.value) };
}
