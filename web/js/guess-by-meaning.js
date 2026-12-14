// Guess by Meaning page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el } from "./shared/widgets.js";
import {
  countLabel,
  headline,
  normalize,
  ranked,
  shareLines,
  tier,
  validate,
} from "./guess-by-meaning-logic.js";

const TITLE = "Guess by Meaning";
const SVG = "http://www.w3.org/2000/svg";
const NOT_A_WORD = "Type one English word, letters only.";

const shell = createShell({
  title: TITLE,
  help: [
    "There is one secret word. Spelling does not matter, only meaning: the closer your guess is in meaning, the higher it scores.",
    "Scores run from 0 to 100, and 100 is the secret word. Hot is 75 and up, Warm 50 and up, Cool 25 and up, Cold below 25.",
    "Guess as often as you like, or give up to see the word.",
  ],
});

const intro = el("p", "text-muted", "Find the secret word. The closer in meaning, the higher the score.");

const form = el("form", "meaning-form");
const label = el("label", "", "Guess a word");
label.htmlFor = "guess";
const input = el("input", "field");
input.id = "guess";
input.type = "text";
input.maxLength = 30;
input.autocomplete = "off";
input.autocapitalize = "none";
input.spellcheck = false;
input.enterKeyHint = "send";
const guessButton = button("Guess", "btn btn-primary");
guessButton.type = "submit";
const entry = el("div", "row");
entry.append(input, guessButton);
form.append(label, entry);

const latest = el("p", "meaning-latest");
const board = el("section", "card meaning-board");
const boardHead = el("div", "meaning-head");
const count = el("span", "text-muted");
boardHead.append(el("h2", "meaning-title", "Guesses, closest first"), count);
const list = el("ol", "meaning-list");
board.append(boardHead, list);

const giveUpButton = button("Give up");
shell.area.append(intro, form, latest, board, giveUpButton);

const daily = await startDaily({
  slug: "guess-by-meaning",
  shell,
  validate,
  messages: {
    unknown_word: "That word is not in the list. Try another.",
    invalid_guess: NOT_A_WORD,
  },
});
if (daily) run();

function bar(score) {
  // An SVG width attribute, since the page allows no inline styles.
  const svg = document.createElementNS(SVG, "svg");
  svg.setAttribute("class", `meaning-bar meaning-${tier(score).toLowerCase()}`);
  svg.setAttribute("viewBox", "0 0 100 10");
  svg.setAttribute("preserveAspectRatio", "none");
  svg.setAttribute("aria-hidden", "true");
  const fill = document.createElementNS(SVG, "rect");
  fill.setAttribute("width", String(score));
  fill.setAttribute("height", "10");
  svg.appendChild(fill);
  return svg;
}

function row(guess, isLatest) {
  const li = el("li", isLatest ? "meaning-row meaning-new" : "meaning-row");
  const value = el("span", "meaning-value");
  value.append(el("span", "meaning-tier", tier(guess.score)), el("span", "text-mono", String(guess.score)));
  li.append(el("span", "meaning-word", guess.word), bar(guess.score), value);
  return li;
}

function run() {
  const state = daily.saved || { guesses: [], status: "playing" };
  let last = null;
  let confirming = false;
  const over = () => state.status !== "playing";

  function setConfirming(on) {
    confirming = on;
    giveUpButton.textContent = on ? "Really give up? Press again" : "Give up";
    giveUpButton.classList.toggle("btn-warning", on);
  }

  function render() {
    list.textContent = "";
    for (const guess of ranked(state.guesses)) list.appendChild(row(guess, guess === last));
    board.hidden = state.guesses.length === 0;
    count.textContent = countLabel(state.guesses.length);
    latest.textContent = last ? `Latest: ${last.word} · ${tier(last.score)} ${last.score}` : "";
    latest.hidden = !last || over();
    form.hidden = over();
    giveUpButton.hidden = over();
    intro.hidden = over();
  }

  function finish(focus) {
    const title = headline(state.status, state.guesses);
    shell.showEnding({
      headline: title,
      share: shareText(TITLE, title, shareLines(state.guesses)),
      detail: el("p", "", `The word was ${state.answer}.`),
      focus,
      result: { solved: state.status === "won", score: state.guesses.length },
    });
  }

  function end(reply) {
    state.status = reply.status;
    state.answer = reply.answer;
  }

  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    setConfirming(false);
    shell.showError("");
    if (over() || input.value.trim() === "") return;
    const word = normalize(input.value);
    if (!word) {
      shell.showError(NOT_A_WORD);
      return;
    }
    const earlier = state.guesses.find((g) => g.word === word);
    if (earlier) {
      shell.showError(`You already guessed ${word}: ${tier(earlier.score)} ${earlier.score}.`);
      input.select();
      return;
    }
    shell.timer.start();
    const reply = await daily.move({ guess: word });
    if (!reply) {
      input.select();
      return;
    }
    if (over() || state.guesses.some((g) => g.word === reply.word)) return;
    last = { word: reply.word, score: reply.score };
    state.guesses.push(last);
    if (reply.status === "won") end(reply);
    daily.save(state);
    input.value = "";
    render();
    if (over()) finish(true);
    else {
      input.focus();
      shell.announce(`${last.word}: ${tier(last.score)}, ${last.score}.`);
    }
  });

  giveUpButton.addEventListener("click", async () => {
    if (!confirming) {
      setConfirming(true);
      return;
    }
    setConfirming(false);
    const reply = await daily.move({ giveUp: true });
    if (!reply || over()) return;
    end(reply);
    daily.save(state);
    render();
    finish(true);
  });
  giveUpButton.addEventListener("blur", () => setConfirming(false));

  render();
  if (over()) finish(false);
  else {
    if (state.guesses.length) shell.announce(`Restored ${countLabel(state.guesses.length)}.`);
    input.focus();
  }
}
