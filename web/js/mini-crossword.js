// Mini Crossword page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { buildKeyboard, button, el, keepFocus, onKey } from "./shared/widgets.js";
import {
  SIZE,
  arrow,
  backspace,
  emptyCells,
  entryAt,
  entryCells,
  firstSelection,
  headline,
  isArrow,
  isFull,
  isOpen,
  sameRows,
  select,
  selectEntry,
  solutionCells,
  stepEntry,
  struck,
  toRows,
  typeLetter,
  validate,
  wrongSquares,
} from "./mini-crossword-logic.js";

const TITLE = "Mini Crossword";
const NAMES = { across: "Across", down: "Down" };
const shell = createShell({
  title: TITLE,
  wide: true,
  help: [
    "Fill the grid so that every Across and Down answer matches its clue.",
    "Pick a square or a clue and type. Pick the current square again to switch direction.",
    "The grid is checked when it is full, or when you press Check. Wrong squares get an ✕.",
    "On a call, split up: half the team takes Across, half takes Down.",
  ],
});

const daily = await startDaily({ slug: "mini-crossword", shell, validate });
if (daily) run();

function run() {
  const puzzle = daily.puzzle;
  const saved = daily.saved;
  let cells = saved ? saved.cells : emptyCells();
  let checks = saved ? saved.checks : 0;
  let checked = saved ? saved.checked : null;
  let reply = saved ? saved.reply : null;
  let sel = firstSelection(puzzle);
  let checking = false;
  let confirming = false;
  const over = () => reply !== null && reply.status !== "playing";

  const clueBar = el("p", "cw-current");
  clueBar.setAttribute("aria-live", "polite");
  const clueLabel = el("span", "cw-num");
  const clueText = el("span");
  clueBar.append(clueLabel, clueText);

  const grid = el("div", "cw-grid");
  grid.setAttribute("role", "group");
  grid.setAttribute("aria-label", "Crossword grid");
  keepFocus(grid);
  const numbers = new Map([...puzzle.across, ...puzzle.down].map((e) => [e.row * SIZE + e.col, e.num]));
  const squares = Array.from({ length: SIZE * SIZE }, (_, i) => {
    if (!isOpen(puzzle, i)) {
      const block = el("div", "cw-cell cw-block");
      block.setAttribute("aria-hidden", "true");
      grid.appendChild(block);
      return null;
    }
    const square = button("", "cw-cell");
    const letter = el("span", "cw-letter");
    square.append(el("span", "cw-number", numbers.has(i) ? String(numbers.get(i)) : ""), letter);
    square.addEventListener("click", () => {
      sel = select(puzzle, sel, i);
      render();
    });
    grid.appendChild(square);
    return { square, letter };
  });

  const note = el("p", "text-muted cw-note");
  const keyboard = el("div");
  const rows = ["QWERTYUIOP", "ASDFGHJKL", "ZXCVBNM"].map((letters) => [...letters]);
  rows[2].push({ label: "⌫", value: "Backspace", name: "Backspace", wide: true });
  buildKeyboard(keyboard, rows, press);
  const checkButton = button("Check", "btn btn-primary");
  const giveUpButton = button("Give up");
  const actions = el("div", "row cw-actions");
  actions.append(checkButton, giveUpButton);
  keepFocus(actions);

  const board = el("div", "cw-board");
  board.append(clueBar, grid, note, keyboard, actions);

  const side = el("div", "side");
  const clueButtons = { across: new Map(), down: new Map() };
  for (const dir of ["across", "down"]) {
    const section = el("section", "cw-clues");
    const list = el("ul", "cw-list");
    section.append(el("h2", "cw-heading", NAMES[dir]), list);
    for (const entry of puzzle[dir]) {
      const item = el("li");
      const clue = button("", "cw-clue");
      const solved = el("span", "sr-only");
      clue.append(el("span", "cw-num", String(entry.num)), el("span", "cw-text", entry.clue), solved);
      clue.addEventListener("click", () => {
        sel = selectEntry(cells, entry, dir);
        render();
      });
      keepFocus(clue);
      clueButtons[dir].set(entry.num, { clue, solved });
      item.appendChild(clue);
      list.appendChild(item);
    }
    side.appendChild(section);
  }
  side.appendChild(el("p", "text-muted", "On a call, split up: half the team takes Across, half takes Down."));

  const split = el("div", "split");
  split.append(board, side);
  shell.area.appendChild(split);

  function render() {
    const shown = over() ? solutionCells(reply.solution) : cells;
    const mine = toRows(puzzle, cells);
    const wrong = over() ? new Set() : wrongSquares(mine, checked, reply);
    const current = entryAt(puzzle, sel.cursor, sel.dir);
    const active = new Set(entryCells(current, sel.dir));
    squares.forEach((s, i) => {
      if (!s) return;
      const revealed = over() && cells[i] !== shown[i];
      s.letter.textContent = shown[i];
      s.square.classList.toggle("cw-active", active.has(i));
      s.square.classList.toggle("cw-cursor", i === sel.cursor);
      s.square.classList.toggle("cw-wrong", wrong.has(i));
      s.square.classList.toggle("cw-revealed", revealed);
      s.square.tabIndex = i === sel.cursor ? 0 : -1;
      const parts = [`Row ${Math.floor(i / SIZE) + 1}, column ${(i % SIZE) + 1}`, shown[i] || "empty"];
      if (numbers.has(i)) parts.unshift(`Number ${numbers.get(i)}`);
      if (wrong.has(i)) parts.push("wrong");
      if (revealed) parts.push("revealed");
      s.square.setAttribute("aria-label", parts.join(", "));
      if (i === sel.cursor) s.square.setAttribute("aria-current", "true");
      else s.square.removeAttribute("aria-current");
    });

    clueLabel.textContent = `${current.num} ${NAMES[sel.dir]}`;
    clueText.textContent = current.clue;

    for (const dir of ["across", "down"]) {
      const done = struck(puzzle, mine, checked, reply, dir);
      for (const [num, { clue, solved }] of clueButtons[dir]) {
        clue.classList.toggle("cw-solved", done.has(num));
        solved.textContent = done.has(num) ? " (solved)" : "";
        if (dir === sel.dir && num === current.num) clue.setAttribute("aria-current", "true");
        else clue.removeAttribute("aria-current");
      }
    }

    note.textContent = "";
    if (wrong.size > 0) note.textContent = `${wrong.size} wrong square${wrong.size === 1 ? "" : "s"}, marked ✕.`;
    else if (!over() && reply && sameRows(mine, checked)) note.textContent = "No mistakes so far.";
    keyboard.hidden = over();
    actions.hidden = over();
    giveUpButton.textContent = confirming ? "Confirm give up" : "Give up";
    giveUpButton.classList.toggle("btn-warning", confirming);
  }

  const save = () => daily.save({ cells, checks, checked, reply });

  function finish(focus) {
    const title = headline(reply.status, checks);
    const detail =
      reply.status === "given_up"
        ? el("p", "text-muted", "The answers are in the grid. Dashed squares were filled in for you.")
        : null;
    shell.showEnding({
      headline: title,
      share: shareText(TITLE, title),
      detail,
      focus,
      result: { solved: reply.status === "solved", score: checks },
    });
  }

  async function check(giveUp) {
    if (checking || over()) return;
    const sent = toRows(puzzle, cells);
    // The same grid gets the same answer: do not send or count it again.
    if (!giveUp && sameRows(sent, checked)) {
      render();
      shell.announce(note.textContent);
      return;
    }
    checking = true;
    const answer = await daily.move({ grid: sent, giveUp });
    checking = false;
    if (!answer) return;
    checked = sent;
    reply = answer;
    if (!giveUp && reply.status === "playing") checks++;
    save();
    render();
    if (over()) {
      finish(true);
      return;
    }
    shell.announce(note.textContent);
    // The grid may have been refilled while the check was on its way.
    if (isFull(puzzle, cells) && !sameRows(toRows(puzzle, cells), checked)) await check(false);
  }

  /** A key from either keyboard. Returns true if it was used. */
  function press(key, event) {
    const hadFocus = grid.contains(document.activeElement);
    // A finished grid can still be walked; elsewhere keys are the page's again.
    if (over() && !hadFocus) return false;
    const before = cells;
    if (isArrow(key)) {
      sel = arrow(puzzle, sel, key);
    } else if (key === "Enter") {
      sel = stepEntry(puzzle, cells, sel, event?.shiftKey ? -1 : 1);
    } else if (key === " ") {
      sel = select(puzzle, sel, sel.cursor);
    } else if (!over() && /^[a-z]$/i.test(key)) {
      ({ cells, sel } = typeLetter(puzzle, cells, sel, key));
    } else if (!over() && (key === "Backspace" || key === "Delete")) {
      ({ cells, sel } = backspace(puzzle, cells, sel));
    } else {
      return false;
    }
    const changed = cells.some((ch, i) => ch !== before[i]);
    if (changed) {
      confirming = false;
      shell.timer.start();
      shell.showError("");
      save();
    }
    render();
    if (hadFocus) squares[sel.cursor].square.focus();
    if (changed && isFull(puzzle, cells)) check(false);
    return true;
  }

  onKey(press);
  checkButton.addEventListener("click", () => {
    confirming = false;
    if (cells.every((ch) => ch === "")) {
      render();
      shell.showError("Type some letters first.");
      return;
    }
    shell.showError("");
    shell.timer.start();
    check(false);
  });
  giveUpButton.addEventListener("click", () => {
    if (!confirming) {
      confirming = true;
      render();
      shell.announce("Press again to give up and see the answers.");
      return;
    }
    confirming = false;
    check(true);
  });

  render();
  if (over()) finish(false);
  else if (saved) shell.announce("Restored your grid.");
}
