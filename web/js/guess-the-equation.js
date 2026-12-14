// Guess the Equation page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { buildKeyboard, el, onKey } from "./shared/widgets.js";
import {
  LENGTH,
  TRIES,
  charFor,
  describeRow,
  display,
  erase,
  headline,
  keyStates,
  score,
  shareSquares,
  spoken,
  symbol,
  typeChar,
  validate,
} from "./guess-the-equation-logic.js";

const TITLE = "Guess the Equation";
const STATE_CLASSES = ["tile-correct", "tile-present", "tile-absent"];

const shell = createShell({
  title: TITLE,
  help: [
    "Find the hidden calculation in six tries. It is eight characters long, using digits, + - × ÷ and =.",
    "Every guess must be a true equation. × and ÷ are worked out before + and -, and there is one plain number after the =. On a keyboard, type * for × and / for ÷.",
    "Green: right place. Orange with a dot: in the equation, elsewhere. Grey: not in it, or no more of it. The order must match exactly: 2+3=5 is not 3+2=5.",
  ],
});

const intro = el("p", "text-muted gte-intro", "Find the hidden calculation in six tries. Every guess must be a true equation.");
const board = el("div", "gte-board");
const keypad = el("div", "gte-kb");
keypad.setAttribute("role", "group");
keypad.setAttribute("aria-label", "Keypad");
shell.area.append(intro, board);

const rows = [];
for (let r = 0; r < TRIES; r++) {
  const row = el("div", "gte-row");
  row.setAttribute("role", "img");
  for (let c = 0; c < LENGTH; c++) row.appendChild(el("div", "tile marked gte-tile"));
  board.appendChild(row);
  rows.push(row);
}

const daily = await startDaily({
  slug: "guess-the-equation",
  shell,
  validate,
  messages: {
    not_equation: "That equation is not true.",
    invalid_guess: "That is not an equation.",
    already_guessed: "You already tried that equation.",
  },
});
if (daily) run();

function run() {
  let guesses = daily.saved ? daily.saved.guesses : [];
  let reply = daily.saved ? daily.saved.reply : null;
  let current = "";
  let sending = false;
  const over = () => reply !== null && reply.status !== "playing";

  const operators = ["+", "-", "*", "/", "="].map((ch) => ({ label: symbol(ch), value: ch, name: spoken(ch) }));
  shell.area.appendChild(keypad);
  const keys = buildKeyboard(
    keypad,
    [
      [..."1234567890"],
      [
        { label: "Enter", value: "ENTER", name: "Enter", wide: true },
        ...operators,
        { label: "Back", value: "BACKSPACE", name: "Backspace", wide: true },
      ],
    ],
    press,
  );

  function setState(node, state) {
    node.classList.remove(...STATE_CLASSES);
    if (state) node.classList.add(`tile-${state}`);
  }

  function render() {
    rows.forEach((row, r) => {
      const done = r < guesses.length;
      const active = !over() && r === guesses.length;
      const text = done ? guesses[r] : active ? current : "";
      row.classList.toggle("is-active", active);
      [...row.children].forEach((tile, c) => {
        const ch = text[c] || "";
        tile.textContent = symbol(ch);
        tile.classList.toggle("is-filled", ch !== "" && !done);
        setState(tile, done ? reply.results[r][c] : null);
      });
      let label = `Guess ${r + 1}: empty`;
      if (done) label = describeRow(r, text, reply.results[r]);
      else if (text) label = `Guess ${r + 1}, typing: ${[...text].map(spoken).join(" ")}`;
      row.setAttribute("aria-label", label);
    });
    const best = reply ? keyStates(guesses, reply.results) : {};
    for (const [value, key] of keys) {
      if (charFor(value) === null) continue;
      const state = best[value] || null;
      setState(key, state);
      key.classList.toggle("marked", state === "present");
      key.setAttribute("aria-label", state ? `${spoken(value)}, ${state}` : spoken(value));
    }
    keypad.hidden = over();
  }

  function finish(focus) {
    shell.showEnding({
      headline: headline(guesses, reply),
      share: shareText(TITLE, score(guesses, reply), shareSquares(reply.results)),
      detail: el("p", "gte-answer", `The equation was ${display(reply.answer)}`),
      focus,
      result: { solved: reply.status === "won", score: guesses.length },
    });
  }

  async function submit() {
    if (current.length < LENGTH) {
      shell.showError("Fill all eight squares.");
      return;
    }
    const next = [...guesses, current];
    sending = true;
    const answer = await daily.move({ guesses: next });
    sending = false;
    if (!answer) return; // the row stays editable
    guesses = next;
    reply = answer;
    current = "";
    daily.save({ guesses, reply });
    render();
    const last = guesses.length - 1;
    shell.announce(describeRow(last, guesses[last], reply.results[last]));
    if (over()) finish(true);
  }

  function press(value) {
    if (over() || sending) return;
    if (value === "ENTER") {
      submit();
      return;
    }
    shell.showError("");
    if (value === "BACKSPACE") current = erase(current);
    else {
      shell.timer.start();
      current = typeChar(current, value);
    }
    render();
  }

  onKey((key) => {
    if (over()) return false;
    const value = key === "Enter" ? "ENTER" : key === "Backspace" ? "BACKSPACE" : charFor(key);
    if (value === null) return false;
    press(value);
    return true;
  });

  render();
  if (over()) finish(false);
  else if (reply) shell.announce(`Restored ${guesses.length} earlier guess${guesses.length === 1 ? "" : "es"}.`);
}
