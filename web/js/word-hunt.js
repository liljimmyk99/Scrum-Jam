// Word Hunt page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el, keepFocus, onKey } from "./shared/widgets.js";
import {
  EMPTY,
  SIZE,
  deleteLetter,
  headline,
  localProblem,
  plural,
  shareLines,
  tapCell,
  totalPoints,
  typeLetter,
  validate,
} from "./word-hunt-logic.js";

const TITLE = "Word Hunt";
const shell = createShell({
  title: TITLE,
  wide: true,
  help: [
    "Find words of four or more letters by linking tiles that touch, including diagonally. Each tile once per word.",
    "Tap tiles or type, then press Enter or Submit word. Tap the last tile again to take it back.",
    "One point per letter. Press Finish when you are done to see the words you missed. There is no way to lose.",
    "Rarer words score as bonus words: they are not part of the total.",
  ],
});

const daily = await startDaily({ slug: "word-hunt", shell, validate });
if (daily) run();

function run() {
  const letters = daily.puzzle.grid.join("");
  let found = daily.saved ? daily.saved.found : [];
  let result = daily.saved ? daily.saved.result : null;
  let entry = EMPTY;
  let confirming = false;
  // Words are checked one at a time, in the order they were submitted.
  let queue = Promise.resolve();
  const waiting = new Set();

  const board = el("div", "hunt-board");
  const current = el("div", "hunt-word text-mono");
  const grid = el("div", "hunt-grid");
  grid.setAttribute("role", "group");
  grid.setAttribute("aria-label", "Letter grid, four by four");
  const tiles = [...letters].map((letter, cell) => {
    const tile = button("", "tile hunt-tile");
    const step = el("span", "hunt-step text-mono");
    step.setAttribute("aria-hidden", "true");
    tile.append(step, el("span", "", letter));
    tile.addEventListener("click", () => {
      edit(tapCell(letters, entry, cell));
    });
    keepFocus(tile);
    grid.appendChild(tile);
    return { tile, step, letter };
  });
  const note = el("p", "hunt-note");
  const deleteButton = button("Delete");
  const submitButton = button("Submit word", "btn btn-primary");
  keepFocus(deleteButton);
  keepFocus(submitButton);
  const controls = el("div", "row hunt-controls");
  controls.append(deleteButton, submitButton);
  board.append(current, grid, note, controls);

  const side = el("section", "card stack side");
  side.setAttribute("aria-label", "Found words");
  const summary = el("p", "text-muted");
  const list = el("ul", "hunt-list text-mono");
  // Focusable, so a long list can be scrolled from the keyboard.
  list.tabIndex = 0;
  list.setAttribute("aria-label", "Found words, newest first");
  const finishButton = button("Finish", "btn btn-warning");
  side.append(
    el("h2", "", "Found"),
    summary,
    list,
    el("p", "text-muted", "One point per letter. Longer words are worth more."),
    finishButton,
  );
  const split = el("div", "split");
  split.append(board, side);
  shell.area.appendChild(split);

  function render() {
    const path = entry.path || [];
    current.textContent = entry.word || "Tap or type";
    current.classList.toggle("hunt-word-empty", !entry.word);
    tiles.forEach(({ tile, step, letter }, cell) => {
      const at = path.indexOf(cell);
      step.textContent = at < 0 ? "" : String(at + 1);
      tile.classList.toggle("hunt-tile-on", at >= 0);
      tile.setAttribute("aria-pressed", String(at >= 0));
      const where = `row ${Math.floor(cell / SIZE) + 1}, column ${(cell % SIZE) + 1}`;
      tile.setAttribute("aria-label", `${letter}, ${where}${at < 0 ? "" : `, letter ${at + 1}`}`);
      tile.disabled = result !== null;
    });
    summary.textContent = `${plural(found.length, "word")} · ${plural(totalPoints(found), "point")}. ${daily.puzzle.words} common words are hidden, worth ${daily.puzzle.points} points.`;
    list.textContent = "";
    // Newest first, so the last word is visible without scrolling.
    for (const f of [...found].reverse()) {
      const item = el("li");
      item.append(el("span", "", f.word), el("span", "text-muted", f.bonus ? `bonus ${f.points}` : String(f.points)));
      list.appendChild(item);
    }
    current.hidden = controls.hidden = finishButton.hidden = result !== null;
    finishButton.textContent = confirming ? "Press again to finish" : "Finish";
  }

  function edit(next) {
    if (result) return;
    entry = next;
    confirming = false;
    shell.timer.start();
    shell.showError("");
    note.textContent = entry.path ? "" : `${entry.word} is not on the grid.`;
    shell.announce(note.textContent);
    render();
  }

  function submit() {
    const { word, path } = entry;
    if (result || !word) return;
    const problem = localProblem(word, path, found, daily.puzzle.minLength);
    entry = EMPTY;
    confirming = false;
    note.textContent = problem;
    render();
    if (problem) {
      shell.announce(problem);
      return;
    }
    if (waiting.has(word)) return;
    waiting.add(word);
    queue = queue.then(() => check(word));
  }

  async function check(word) {
    const reply = result ? null : await daily.move({ word });
    waiting.delete(word);
    if (!reply) return;
    if (reply.valid) {
      found = [...found, { word, points: reply.points, bonus: reply.bonus }];
      daily.save({ found, result });
      note.textContent = `${word}: ${reply.points} points${reply.bonus ? " (bonus word)" : ""}.`;
    } else {
      note.textContent = `${word} is not in the word list.`;
    }
    shell.announce(note.textContent);
    render();
  }

  function missedList() {
    const box = el("div", "stack");
    box.appendChild(
      el("p", "", `${result.percent}% of the common-word points: ${result.commonFound} of ${result.commonWords} common words.`),
    );
    const left = result.commonWords - result.commonFound;
    if (left === 0) return box;
    const shown = result.missed.length;
    box.appendChild(el("h3", "", shown < left ? `The longest ${shown} of ${left} missed words` : "Words you missed"));
    const words = el("ul", "hunt-missed text-mono");
    for (const word of result.missed) words.appendChild(el("li", "", word));
    box.appendChild(words);
    return box;
  }

  function finish(focus) {
    entry = EMPTY;
    note.textContent = "";
    render();
    shell.showEnding({
      headline: headline(result),
      share: shareText(TITLE, headline(result), shareLines(result)),
      detail: missedList(),
      focus,
      // No losing in Word Hunt: finding any word counts as solved.
      result: { solved: result.words > 0, score: result.points },
    });
  }

  deleteButton.addEventListener("click", () => edit(deleteLetter(letters, entry)));
  submitButton.addEventListener("click", submit);
  finishButton.addEventListener("click", async () => {
    // aria-disabled, not disabled, so focus stays while the reply is on its way.
    if (finishButton.getAttribute("aria-disabled") === "true") return;
    // Finishing cannot be undone, so it takes two presses.
    if (!confirming) {
      confirming = true;
      render();
      return;
    }
    finishButton.setAttribute("aria-disabled", "true");
    await queue;
    const reply = await daily.move({ finish: true, found: found.map((f) => f.word) });
    finishButton.removeAttribute("aria-disabled");
    confirming = false;
    if (!reply) {
      render();
      return;
    }
    result = reply;
    daily.save({ found, result });
    finish(true);
  });

  onKey((key) => {
    if (result) return false;
    if (/^[a-z]$/i.test(key)) edit(typeLetter(letters, entry, key.toUpperCase()));
    else if (key === "Backspace") edit(deleteLetter(letters, entry));
    else if (key === "Enter") submit();
    else return false;
    return true;
  });

  render();
  if (result) finish(false);
  else if (found.length) shell.announce(`Restored ${found.length} found words.`);
}
