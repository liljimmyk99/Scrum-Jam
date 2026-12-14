// Four at Once page.
import {
  WORD_LENGTH,
  describeGuess,
  headline,
  isOver,
  isSpent,
  keyLabel,
  keyMarks,
  shareGrid,
  shareSummary,
  validate,
} from "./four-at-once-logic.js";
import { backspace, typeLetter } from "./gtw-state.js";
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { buildKeyboard, el, onKey } from "./shared/widgets.js";

const TITLE = "Four at Once";
const KEY_ROWS = ["QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"];
const shell = createShell({
  title: TITLE,
  help: [
    "Find four five-letter words in nine tries. Each guess must be a real word and lands on all four boards.",
    "Green is the right letter in the right spot. Orange with a corner dot is in the word, elsewhere. Gray is not in the word.",
    "A board stops filling once you solve it.",
    "Each letter key has four small marks, placed like the boards: a filled square means right spot on that board, a hollow ring means in the word. A dimmed, dashed key is no use on any open board.",
  ],
});

const daily = await startDaily({
  slug: "four-at-once",
  shell,
  validate,
  messages: {
    invalid_guess: "Enter a five-letter word.",
    not_in_word_list: "Not in the word list.",
    already_guessed: "You already guessed that word.",
    game_over: "This game is already over. Reload the page.",
  },
});
if (daily) run();

function run() {
  const { boards: boardCount, tries } = daily.puzzle;
  let guesses = daily.saved ? daily.saved.guesses : [];
  let reply = daily.saved ? daily.saved.reply : null;
  let current = "";
  let busy = false;

  const intro = el("p", "text-muted four-intro");
  const grid = el("div", "four-boards");
  const boards = Array.from({ length: boardCount }, buildBoard);
  grid.append(...boards.map((b) => b.node));
  const keyboard = el("div", "four-keyboard");
  keyboard.setAttribute("role", "group");
  keyboard.setAttribute("aria-label", "Keyboard");
  const rows = KEY_ROWS.map((letters) => [...letters]);
  rows[2].unshift({ label: "Enter", value: "ENTER", name: "Enter", wide: true });
  rows[2].push({ label: "⌫", value: "BACKSPACE", name: "Backspace", wide: true });
  const keys = buildKeyboard(keyboard, rows, press);
  for (const [value, key] of keys) {
    if (value.length !== 1) continue;
    const marks = el("span", "four-marks");
    marks.setAttribute("aria-hidden", "true");
    for (let b = 0; b < boardCount; b++) marks.appendChild(el("span", "four-mark"));
    key.appendChild(marks);
  }
  shell.area.append(intro, grid, keyboard);

  function buildBoard(_, index) {
    const node = el("div", "four-board");
    const name = el("p", "four-name");
    const table = el("div", "four-grid");
    table.setAttribute("role", "table");
    table.setAttribute("aria-label", `Board ${index + 1}`);
    const tiles = Array.from({ length: tries }, () => {
      const row = el("div", "four-row");
      row.setAttribute("role", "row");
      const cells = Array.from({ length: WORD_LENGTH }, () => {
        const tile = el("div", "tile marked four-tile");
        tile.setAttribute("role", "cell");
        return tile;
      });
      row.append(...cells);
      table.appendChild(row);
      return cells;
    });
    node.append(name, table);
    return { node, name, tiles };
  }

  function renderBoard(view, index) {
    const data = reply ? reply.boards[index] : null;
    const solvedOn = data ? data.solvedOn : 0;
    view.name.textContent = solvedOn ? `Board ${index + 1}: solved in ${solvedOn}` : `Board ${index + 1}`;
    view.node.classList.toggle("is-solved", solvedOn > 0);
    const typing = !solvedOn && !isOver(reply) ? guesses.length : -1;
    view.tiles.forEach((cells, r) => {
      const scored = data && r < data.results.length ? data.results[r] : null;
      cells.forEach((tile, c) => {
        const letter = scored ? guesses[r][c] : r === typing ? current[c] || "" : "";
        const state = scored ? scored[c] : "";
        tile.textContent = letter;
        tile.className = "tile marked four-tile";
        if (state) tile.classList.add(`tile-${state}`);
        if (r === typing) tile.classList.add("is-active");
        tile.setAttribute("aria-label", letter ? `${letter}, ${state || "not yet checked"}` : "empty");
      });
    });
  }

  function render() {
    intro.textContent = isOver(reply)
      ? "Each guess landed on all four boards."
      : `Each guess lands on all four boards. Guess ${guesses.length + 1} of ${tries}.`;
    boards.forEach(renderBoard);
    const marks = keyMarks(guesses, reply);
    for (const [value, key] of keys) {
      if (value.length !== 1) continue;
      const states = marks[value];
      key.classList.toggle("is-spent", Boolean(states) && isSpent(states));
      key.setAttribute("aria-label", keyLabel(value, states));
      [...key.lastElementChild.children].forEach((mark, b) => {
        mark.className = states ? `four-mark is-${states[b]}` : "four-mark";
      });
    }
    keyboard.hidden = isOver(reply);
  }

  function finish(focus) {
    const list = el("ul", "four-answers");
    reply.answers.forEach((word, i) => {
      const on = reply.boards[i].solvedOn;
      list.appendChild(el("li", "", `Board ${i + 1}: ${word} (${on ? `solved in ${on}` : "not solved"})`));
    });
    shell.showEnding({
      headline: headline(reply, tries),
      share: shareText(TITLE, shareSummary(reply, tries), shareGrid(reply)),
      detail: list,
      focus,
      result: { solved: reply.status !== "lost", score: guesses.length },
    });
  }

  async function submit() {
    if (current.length < WORD_LENGTH) {
      shell.showError("Not enough letters.");
      return;
    }
    const next = [...guesses, current];
    busy = true;
    const answer = await daily.move({ guesses: next });
    busy = false;
    if (!answer) return; // the row stays editable
    guesses = next;
    reply = answer;
    current = "";
    daily.save({ guesses, reply });
    shell.announce(describeGuess(guesses, reply));
    render();
    if (isOver(reply)) finish(true);
  }

  function press(value) {
    if (busy || isOver(reply)) return;
    if (value === "ENTER") {
      submit();
      return;
    }
    shell.showError("");
    if (value === "BACKSPACE") {
      current = backspace(current);
    } else {
      shell.timer.start();
      current = typeLetter(current, value);
    }
    render();
  }

  onKey((key) => {
    if (isOver(reply)) return false;
    if (key === "Enter") press("ENTER");
    else if (key === "Backspace") press("BACKSPACE");
    else if (/^[a-zA-Z]$/.test(key)) press(key.toUpperCase());
    else return false;
    return true;
  });

  render();
  if (isOver(reply)) finish(false);
  else if (reply) shell.announce(`Restored ${guesses.length} earlier guess${guesses.length === 1 ? "" : "es"}.`);
}
