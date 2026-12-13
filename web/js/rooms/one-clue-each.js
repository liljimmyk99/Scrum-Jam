// One Clue Each: one-word clues for a teammate, matching ones thrown out
// (internal/games/oneclueeach).
import { button, el } from "../shared/widgets.js";
import { countdown, loadStyle, nameOf, playerChip, setText } from "./common.js";
import {
  cluesInText,
  headline,
  removedText,
  resultText,
  roleOf,
  scoreText,
  sentText,
  surviveText,
  waitingForGuess,
} from "./one-clue-each-logic.js";

export const messages = {
  too_late: "That turn has moved on.",
  one_word: "A clue is one word: no spaces, and at least one letter or number.",
  not_your_job: "That is someone else's job this turn.",
};

/** A labelled text box and its send button, as a form. */
function entryForm(id, labelText, sendText, hintText) {
  const form = el("form", "stack clue-form");
  const label = el("label", "clue-label", labelText);
  label.htmlFor = id;
  const input = el("input", "clue-input");
  input.id = id;
  input.type = "text";
  input.maxLength = 24;
  input.autocomplete = "off";
  input.setAttribute("autocapitalize", "none");
  input.required = true;
  const hint = el("p", "clue-hint text-muted", hintText);
  hint.id = `${id}-hint`;
  input.setAttribute("aria-describedby", hint.id);
  const send = el("button", "btn btn-primary room-wide", sendText);
  send.type = "submit";
  form.append(label, input, hint, send);
  return { form, input, send };
}

export function mount(container, { move, announce }) {
  loadStyle("one-clue-each");
  const top = el("div", "room-status");
  const score = el("span", "text-muted");
  const clock = el("span", "text-mono clue-clock");
  top.append(score, clock);
  const who = el("h3", "clue-who");

  const secret = el("section", "card clue-secret");
  const word = el("p", "clue-word");
  const secretNote = el("p", "text-muted");
  secret.append(el("p", "text-muted", "The secret word"), word, secretNote);

  const result = el("p", "card clue-result");

  const clueForm = entryForm(
    "clue-text",
    "Your one-word clue",
    "Send clue",
    "If someone writes the same clue, both are thrown out. Pick something less obvious.",
  );
  clueForm.form.addEventListener("submit", (event) => {
    event.preventDefault();
    const clue = clueForm.input.value.trim();
    if (clue) move({ turn: current.turn, clue });
  });
  const sent = el("p", "room-note clue-sent");
  // Always in the page, so screen readers hear the text arrive.
  sent.setAttribute("role", "status");

  const progress = el("div", "room-status text-muted");
  const count = el("span");
  const dots = el("span", "clue-dots");
  dots.setAttribute("aria-hidden", "true");
  progress.append(count, dots);

  const board = el("section", "card stack");
  const boardHead = el("div", "room-status");
  const survive = el("span", "text-muted");
  boardHead.append(el("h4", "", "Clues are in"), survive);
  const list = el("ul", "clue-list");
  board.append(boardHead, list);

  const guessForm = entryForm("clue-guess", "Your one guess", "Guess", "You get one guess. Passing is allowed.");
  guessForm.form.addEventListener("submit", (event) => {
    event.preventDefault();
    const guess = guessForm.input.value.trim();
    if (guess) move({ turn: current.turn, guess });
  });
  const pass = button("Pass", "btn room-wide");
  pass.addEventListener("click", (event) => event.detail > 1 || move({ turn: current.turn, pass: true }));
  guessForm.form.appendChild(pass);

  const status = el("p", "room-note text-muted");
  const next = button("Next round", "btn btn-primary room-wide");
  next.addEventListener("click", (event) => event.detail > 1 || move({ turn: current.turn, next: true }));

  container.append(top, who, result, secret, clueForm.form, sent, progress, board, guessForm.form, status, next);

  const clockdown = countdown(clock);
  let current = null;
  let turn = 0;
  let drawn = "";
  let told = "";

  function drawClues(view, state) {
    const clues = view.clues || [];
    const key = JSON.stringify([view.turn, clues, state.players.map((p) => p.name)]);
    if (key === drawn) return;
    drawn = key;
    list.textContent = "";
    for (const c of clues) {
      const row = el("li", "clue-row");
      const right = el("span", "clue-given");
      if (c.removed) right.appendChild(el("span", "room-badge", removedText(c.why)));
      if (c.text) right.appendChild(el(c.removed ? "s" : "strong", "clue-text", c.text));
      row.append(playerChip(state, c.id, c.name), right);
      list.appendChild(row);
    }
    if (clues.length === 0) list.appendChild(el("li", "clue-row text-muted", "Nobody sent a clue."));
  }

  return {
    update(view, state) {
      current = view;
      const role = roleOf(view, state);
      const name = nameOf(state, view.guesser.id, view.guesser.name);
      if (view.turn !== turn) {
        turn = view.turn;
        // After a reconnect the box shows the clue already sent.
        clueForm.input.value = view.yourClue || "";
        guessForm.input.value = "";
      }
      const clueing = view.phase === "clue";
      const guessing = view.phase === "guess";
      const revealed = view.phase === "reveal";

      setText(score, scoreText(view));
      clockdown.set(view.secondsLeft);
      setText(who, headline(view, role, name));

      secret.hidden = !view.word;
      setText(word, view.word || "");
      setText(secretNote, revealed ? "Revealed to everyone." : `Hidden from ${name}. Don't say it out loud.`);
      result.hidden = !revealed;
      setText(result, revealed ? resultText(view, role, name) : "");

      clueForm.form.hidden = !clueing || role !== "giver";
      setText(clueForm.send, view.yourClue ? "Change clue" : "Send clue");
      setText(sent, clueForm.form.hidden || !view.yourClue ? "" : sentText(view.yourClue));

      progress.hidden = !clueing;
      setText(count, cluesInText(view));
      if (dots.childElementCount !== view.clueGivers) {
        dots.textContent = "";
        for (let i = 0; i < view.clueGivers; i++) dots.appendChild(el("span", "clue-dot"));
      }
      [...dots.children].forEach((dot, i) => dot.classList.toggle("clue-dot-in", i < view.cluesIn));

      board.hidden = clueing;
      if (!clueing) {
        setText(survive, surviveText(view.clues || []));
        drawClues(view, state);
      }

      guessForm.form.hidden = !guessing || role !== "guesser";

      let line = "";
      if (clueing && role !== "giver") line = "The others are writing clues.";
      else if (guessing && role === "giver") line = waitingForGuess(view.clues, name);
      else if (guessing && role === "watcher") line = `${name} gets one guess.`;
      status.hidden = !line;
      setText(status, line);

      next.hidden = !revealed || role === "watcher";
      setText(next, view.turn === view.total ? "Finish" : "Next round");

      let news = `Round ${view.turn}. ${headline(view, role, name)}. Write your clues.`;
      if (role === "guesser") news = `Round ${view.turn}. You are guessing. The others are writing clues.`;
      if (guessing) news = role === "guesser" ? `Clues are in. ${surviveText(view.clues || [])}. Make your guess.` : `Clues are in. ${surviveText(view.clues || [])}.`;
      if (revealed) news = resultText(view, role, name);
      if (news !== told) announce(news);
      told = news;
    },
    destroy: () => clockdown.stop(),
  };
}
