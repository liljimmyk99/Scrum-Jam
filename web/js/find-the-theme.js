// Find the Theme page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el, keepFocus, onKey } from "./shared/widgets.js";
import {
  GIVE_UP,
  HINT,
  SIZE,
  cleanWord,
  headline,
  hintCount,
  isWord,
  position,
  shareMarks,
  spell,
  tapCell,
  validate,
} from "./find-the-theme-logic.js";

const TITLE = "Find the Theme";
const COLORS = 4;
const shell = createShell({
  title: TITLE,
  wide: true,
  help: [
    "Every hidden word fits today's theme.",
    "Tap the letters of a word in order, each next to the one before it (diagonals count), or type the word. Then submit.",
    "Tap the last letter again to take it back. A hint shows where one word starts. Give up shows the rest.",
  ],
});

const split = el("div", "split");
const board = el("div", "ftt-board");
const grid = el("div", "ftt-grid");
grid.setAttribute("role", "group");
grid.setAttribute("aria-label", "Letter grid");

const form = el("form", "row");
const input = el("input", "field text-mono ftt-input");
input.type = "text";
input.maxLength = 12;
input.autocomplete = "off";
input.spellcheck = false;
input.setAttribute("autocapitalize", "characters");
input.setAttribute("aria-label", "Word");
input.placeholder = "Type or tap a word";
const submitButton = el("button", "btn btn-primary", "Submit");
submitButton.type = "submit";
const clearButton = button("Clear");
keepFocus(clearButton);
form.append(input, submitButton, clearButton);
board.append(grid, form);

const side = el("div", "side");
const themeCard = el("section", "card");
const theme = el("p", "ftt-theme");
themeCard.append(el("p", "text-muted", "Today's theme"), theme);
const wordsCard = el("section", "card stack");
const count = el("p", "text-muted");
const list = el("ul", "ftt-list");
wordsCard.append(el("h2", "", "Words"), count, list);
const tools = el("div", "row");
const hintButton = button("Show a hint");
const giveUpButton = button("Give up");
keepFocus(hintButton);
keepFocus(giveUpButton);
tools.append(hintButton, giveUpButton);
side.append(themeCard, wordsCard, tools);
split.append(board, side);
shell.area.appendChild(split);

const daily = await startDaily({
  slug: "find-the-theme",
  shell,
  validate,
  messages: {
    invalid_word: "Words are 3 to 12 letters.",
    already_found: "You already found that word.",
    no_more_hints: "Every word left already has a hint.",
  },
});
if (daily) run();
else split.hidden = true;

function run() {
  const { grid: letters, lengths } = daily.puzzle;
  let actions = daily.saved ? daily.saved.actions : [];
  let reply = daily.saved ? daily.saved.reply : null;
  let picked = []; // cells tapped, in order
  let confirming = false; // Give up takes two presses
  const over = () => reply !== null && reply.status !== "playing";
  const found = () => (reply ? reply.found : []);
  theme.textContent = daily.puzzle.theme;

  const cells = [];
  for (let cell = 0; cell < SIZE * SIZE; cell++) {
    const b = button(spell(letters, [cell]), "ftt-cell");
    const mark = el("span", "ftt-mark");
    mark.setAttribute("aria-hidden", "true");
    b.appendChild(mark);
    keepFocus(b);
    b.addEventListener("click", () => {
      if (over()) return;
      picked = tapCell(picked, cell);
      input.value = spell(letters, picked);
      edited();
    });
    cells.push({ b, mark });
    grid.appendChild(b);
  }

  function edited() {
    shell.timer.start();
    shell.showError("");
    confirming = false;
    render();
  }

  function clear() {
    picked = [];
    input.value = "";
  }

  function render() {
    // Word numbers and colors, by puzzle index.
    const shown = [...found(), ...((reply && reply.revealed) || [])];
    const marks = new Map();
    for (const w of shown) for (const c of w.path) marks.set(c, w);
    const hints = new Map((over() || !reply ? [] : reply.hints).map((h) => [h.cell, h.index]));
    const isFound = new Set(found().map((w) => w.index));

    cells.forEach(({ b, mark }, cell) => {
      const word = marks.get(cell);
      const step = picked.indexOf(cell);
      let name = `${spell(letters, [cell])}, ${position(cell)}`;
      let label = "";
      b.className = "ftt-cell";
      if (word) {
        const got = isFound.has(word.index);
        b.classList.add(got ? `ftt-color-${word.index % COLORS}` : "ftt-revealed");
        label = String(word.index + 1);
        name += `, ${got ? "found" : "revealed"} in word ${word.index + 1}`;
      }
      if (hints.has(cell)) {
        b.classList.add("ftt-hinted");
        label = `${hints.get(cell) + 1}?`;
        name += `, word ${hints.get(cell) + 1} starts here`;
      }
      mark.textContent = label;
      b.setAttribute("aria-pressed", String(step >= 0));
      b.setAttribute("aria-label", name);
      b.disabled = over();
    });

    count.textContent = `${found().length} of ${lengths.length} found`;
    list.textContent = "";
    lengths.forEach((length, index) => {
      const word = shown.find((w) => w.index === index);
      const item = el("li", "ftt-item");
      const swatch = el("span", "ftt-swatch text-mono", String(index + 1));
      let text = `${length} letters`;
      if (word && isFound.has(index)) {
        swatch.classList.add(`ftt-color-${index % COLORS}`);
        text = `${word.word} ✓`;
      } else if (word) {
        swatch.classList.add("ftt-revealed");
        text = `${word.word} (not found)`;
      } else {
        const hint = reply && reply.hints.find((h) => h.index === index);
        if (hint) text += `, starts at ${position(hint.cell)}`;
        item.classList.add("text-muted");
      }
      item.append(swatch, el("span", "text-mono", text));
      list.appendChild(item);
    });

    // aria-disabled, not disabled: the last hint must not drop keyboard focus.
    const noHints = found().length + (reply ? reply.hints.length : 0) >= lengths.length;
    hintButton.setAttribute("aria-disabled", String(noHints));
    giveUpButton.textContent = confirming ? "Press again to give up" : "Give up";
    giveUpButton.classList.toggle("btn-warning", confirming);
    tools.hidden = over();
    form.hidden = over();
  }

  async function act(action) {
    const next = [...actions, action];
    const answer = await daily.move({ actions: next });
    if (!answer) return;
    shell.timer.start();
    confirming = false;
    if (answer.miss) {
      shell.showError("Not one of today's words.");
      clear();
      render();
      return;
    }
    actions = next;
    reply = answer;
    daily.save({ actions, reply });
    if (action === HINT) {
      const hint = reply.hints[reply.hints.length - 1];
      shell.announce(`Word ${hint.index + 1} starts at ${position(hint.cell)}.`);
    } else if (action !== GIVE_UP) {
      clear();
      shell.announce(`Found ${action}.`);
    } else {
      clear();
    }
    render();
    if (over()) finish(true);
  }

  function finish(focus) {
    const total = lengths.length;
    const text = headline(reply, total);
    const summary = `${text}, ${hintCount(reply.hintsUsed)}`;
    shell.showEnding({
      headline: summary,
      share: shareText(TITLE, summary, [shareMarks(actions, reply, total)]),
      focus,
      result: { solved: reply.status === "won", score: reply.hintsUsed },
    });
  }

  input.addEventListener("input", () => {
    picked = [];
    input.value = cleanWord(input.value);
    edited();
  });
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const word = input.value;
    shell.showError("");
    if (!isWord(word)) {
      shell.showError("Words are 3 to 12 letters.");
    } else if (found().some((w) => w.word === word)) {
      shell.showError("You already found that word.");
      clear();
      render();
    } else {
      act(word);
    }
  });
  clearButton.addEventListener("click", () => {
    clear();
    edited();
  });
  hintButton.addEventListener("click", () => {
    if (hintButton.getAttribute("aria-disabled") === "true") return;
    shell.showError("");
    act(HINT);
  });
  giveUpButton.addEventListener("click", () => {
    if (confirming) {
      act(GIVE_UP);
    } else {
      confirming = true;
      render();
    }
  });
  // Typing with focus elsewhere goes to the word box; Enter submits it.
  onKey((key) => {
    if (over()) return false;
    if (key === "Enter") form.requestSubmit();
    else if (key === "Backspace") {
      picked = picked.slice(0, -1);
      input.value = input.value.slice(0, -1);
      edited();
    } else if (/^[a-z]$/i.test(key)) {
      input.focus();
      picked = [];
      input.value = cleanWord(input.value + key).slice(0, 12);
      edited();
    } else return false;
    return true;
  });

  render();
  if (over()) finish(false);
  else if (reply) shell.announce(`Restored ${found().length} found words.`);
}
