// Crack the Brackets page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el } from "./shared/widgets.js";
import {
  MAX_GUESS,
  headline,
  isOpen,
  normalize,
  progress,
  shareLines,
  summary,
  validate,
} from "./crack-the-brackets-logic.js";

const TITLE = "Crack the Brackets";
const shell = createShell({
  title: TITLE,
  help: [
    "Every bracket is a clue. Solve the innermost ones first; each answer fills in and unlocks the clue around it.",
    "Type the answer to any outlined clue. There is no limit on tries, and you can give up to see every answer.",
  ],
});

const sentence = el("p", "crack-sentence card");

const form = el("form", "crack-form");
const label = el("label", "", "Answer any outlined clue");
label.htmlFor = "answer";
const input = el("input", "field crack-input text-mono");
input.id = "answer";
input.type = "text";
input.maxLength = MAX_GUESS;
input.autocomplete = "off";
input.spellcheck = false;
input.setAttribute("autocapitalize", "characters");
const enter = button("Enter", "btn btn-primary");
enter.type = "submit";
form.append(label, input, enter);

const count = el("span", "text-muted");
const legend = el("ul", "crack-legend text-muted");
for (const [className, sample, text] of [
  ["crack-open", "[ ]", "Ready to solve"],
  ["crack-answer", "A", "Solved"],
  ["crack-locked", "[ ]", "Locked until the inside is solved"],
]) {
  const item = el("li");
  const mark = el("span", `${className} text-mono`, sample);
  mark.setAttribute("aria-hidden", "true");
  item.append(mark, el("span", "", text));
  legend.appendChild(item);
}

const giveUp = button("Give up");
const confirmGiveUp = button("Yes, reveal everything", "btn btn-warning");
const keepPlaying = button("Keep playing");
const quit = el("div", "row");
quit.append(giveUp, confirmGiveUp, keepPlaying);

const controls = el("div", "game-area");
controls.append(form, count, legend, quit);
shell.area.append(sentence, controls);

const daily = await startDaily({
  slug: "crack-the-brackets",
  shell,
  validate,
  messages: {
    invalid_guess: "Type an answer with letters or numbers.",
    invalid_history: "Today's puzzle has changed. Clear this site's data to start over.",
  },
});
if (daily) run();

function segmentNodes(segments) {
  return segments.map((s) => {
    if (!s.clue) return document.createTextNode(s.text);
    const c = s.clue;
    if (c.answer) {
      const node = el("span", c.revealed ? "crack-revealed" : "crack-answer", c.answer);
      node.prepend(el("span", "sr-only", c.revealed ? "revealed: " : "solved: "));
      return node;
    }
    const open = isOpen(c);
    const node = el("span", open ? "crack-open" : "crack-locked");
    node.append(el("span", "sr-only", open ? "open clue: " : "locked clue: "), "[", ...segmentNodes(c.parts), "]");
    return node;
  });
}

function run() {
  let solved = daily.saved ? daily.saved.solved : [];
  let wrong = daily.saved ? daily.saved.wrong : [];
  let reply = daily.saved ? daily.saved.reply : null;
  const over = () => reply !== null && reply.status !== "playing";

  function confirmQuit(asking) {
    giveUp.hidden = asking;
    confirmGiveUp.hidden = !asking;
    keepPlaying.hidden = !asking;
  }

  function render() {
    sentence.replaceChildren(...segmentNodes(reply ? reply.view : daily.puzzle.view));
    count.textContent = progress(solved.length, daily.puzzle.total);
    controls.hidden = over();
  }

  function answerList() {
    const list = el("ol", "crack-list");
    for (const a of reply.answers) {
      const item = el("li");
      item.append(
        el("span", "text-muted", `${a.clue}: `),
        el("strong", "text-mono", a.answer),
        el("span", "text-muted", a.solved ? "" : " (revealed)"),
      );
      list.appendChild(item);
    }
    return list;
  }

  function finish(focus) {
    shell.showEnding({
      headline: headline(reply),
      share: shareText(TITLE, summary(reply, wrong.length), shareLines(reply)),
      detail: answerList(),
      focus,
      result: { solved: reply.status !== "gave_up", score: wrong.length },
    });
  }

  // Sends one move and returns the reply, or null.
  async function send(move) {
    const answer = await daily.move({ solved, ...move });
    if (!answer) return null;
    reply = answer;
    return answer;
  }

  function update() {
    daily.save({ solved, wrong, reply });
    render();
    if (over()) finish(true);
  }

  input.addEventListener("input", () => shell.timer.start());
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const guess = input.value.trim();
    const norm = normalize(guess);
    if (!norm || over()) return;
    shell.timer.start();
    confirmQuit(false);
    const answer = await send({ guess });
    if (!answer) return;
    input.value = "";
    if (answer.found) {
      solved = [...solved, answer.found];
      shell.announce(`Solved: ${answer.found}. ${progress(solved.length, answer.total)}.`);
    } else if (wrong.includes(norm)) {
      shell.showError("You already tried that.");
    } else {
      wrong = [...wrong, norm];
      shell.showError("That does not answer an outlined clue.");
    }
    update();
  });

  giveUp.addEventListener("click", () => {
    confirmQuit(true);
    keepPlaying.focus();
  });
  keepPlaying.addEventListener("click", () => {
    confirmQuit(false);
    giveUp.focus();
  });
  confirmGiveUp.addEventListener("click", async () => {
    if (await send({ giveUp: true })) update();
  });

  confirmQuit(false);
  render();
  if (over()) finish(false);
  else if (reply) shell.announce(`Restored. ${progress(solved.length, daily.puzzle.total)}.`);
}
