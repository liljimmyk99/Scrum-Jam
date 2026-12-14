// Group the Words page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el } from "./shared/widgets.js";
import {
  GROUP_SIZE,
  alreadyGuessed,
  headline,
  remaining,
  shareSquares,
  shuffle,
  toggle,
  validate,
} from "./group-the-words-logic.js";

const TITLE = "Group the Words";
const shell = createShell({
  title: TITLE,
  help: [
    "Sort the sixteen words into four groups of four that belong together.",
    "Pick four words and submit. Four mistakes ends the game.",
  ],
});

const found = el("div", "game-area");
const grid = el("div", "words");
const mistakes = el("span", "text-muted");
const shuffleButton = button("Shuffle");
const clearButton = button("Clear");
const submitButton = button("Submit", "btn btn-primary");
const actions = el("div", "row");
actions.append(mistakes, shuffleButton, clearButton, submitButton);
shell.area.append(found, grid, actions);

const daily = await startDaily({
  slug: "group-the-words",
  shell,
  validate,
  messages: { already_guessed: "You already tried that group." },
});
if (daily) run();

function run() {
  let order = shuffle(daily.puzzle.words, Math.random);
  let guesses = daily.saved ? daily.saved.guesses : [];
  let reply = daily.saved ? daily.saved.reply : null;
  let picked = [];
  const over = () => reply !== null && reply.status !== "playing";

  function render() {
    found.textContent = "";
    // A finished game shows every set; a running one only those found.
    const sets = reply ? (over() ? reply.groups : reply.solved) : [];
    for (const set of sets) {
      const box = el("div", `found found-${set.index}`);
      box.append(el("div", "found-name", set.name), el("div", "", set.words.join(", ")));
      found.appendChild(box);
    }
    grid.textContent = "";
    for (const word of over() ? [] : remaining(order, reply)) {
      const tile = button(word, "btn word");
      tile.setAttribute("aria-pressed", String(picked.includes(word)));
      tile.addEventListener("click", () => {
        picked = toggle(picked, word);
        shell.timer.start();
        shell.showError("");
        render();
        // Rendering replaced the tile; keep keyboard focus on the same word.
        [...grid.children].find((c) => c.textContent === word)?.focus();
      });
      grid.appendChild(tile);
    }
    const left = reply ? reply.mistakesLeft : daily.puzzle.mistakes;
    mistakes.textContent = `Mistakes left: ${left} of ${daily.puzzle.mistakes}`;
    submitButton.textContent = `Submit (${picked.length} of ${GROUP_SIZE} picked)`;
    submitButton.disabled = picked.length !== GROUP_SIZE;
    actions.hidden = over();
  }

  function finish(focus) {
    shell.showEnding({
      headline: headline(reply),
      share: shareText(TITLE, headline(reply), shareSquares(guesses, reply.groups)),
      focus,
      result: { solved: reply.status !== "lost", score: Math.max(0, daily.puzzle.mistakes - reply.mistakesLeft) },
    });
  }

  shuffleButton.addEventListener("click", () => {
    order = shuffle(order, Math.random);
    render();
  });
  clearButton.addEventListener("click", () => {
    picked = [];
    render();
  });
  submitButton.addEventListener("click", async () => {
    if (alreadyGuessed(guesses, picked)) {
      shell.showError("You already tried that group.");
      return;
    }
    const next = [...guesses, picked];
    const answer = await daily.move({ guesses: next });
    if (!answer) return;
    guesses = next;
    reply = answer;
    daily.save({ guesses, reply });
    const last = reply.results[reply.results.length - 1];
    if (last.group >= 0) {
      picked = [];
      shell.announce(`Group found: ${reply.solved[reply.solved.length - 1].name}.`);
    } else if (!over()) {
      shell.showError(last.oneAway ? "One away." : "Not a group.");
    }
    render();
    if (over()) finish(true);
    // Submit is now disabled, which would drop keyboard focus.
    else if (last.group >= 0) grid.firstElementChild?.focus();
  });

  render();
  if (over()) finish(false);
  else if (reply) shell.announce(`Restored ${guesses.length} earlier guesses.`);
}
