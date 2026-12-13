// Categories: write five answers with one letter, then judge them together
// (internal/games/categories).
import { button, el } from "../shared/widgets.js";
import { countdown, loadStyle, nameOf, playerChip, setText } from "./common.js";
import { confirmedText, createSaver, keptCount, progressText, statusLabel } from "./categories-logic.js";

export const messages = { too_late: "That part of the round is over." };

const COUNT = 5;
const TITLES = { write: "Fill them in", judge: "Judge the answers", result: "What survived" };

export function mount(container, { move, announce }) {
  loadStyle("categories");
  const top = el("div", "room-status");
  const title = el("span");
  const clock = el("span", "text-mono");
  top.append(title, clock);

  // Writing: the letter beside the five fields.
  const write = el("div", "cat-write");
  const side = el("div", "cat-side");
  const letter = el("p", "cat-letter");
  side.append(
    el("p", "text-muted", "Every answer starts with"),
    letter,
    el("p", "text-muted cat-hint", "If someone else writes the same answer, neither of you scores."),
  );
  const form = el("form", "cat-form");
  form.addEventListener("submit", (event) => event.preventDefault());
  const fields = Array.from({ length: COUNT }, (_, i) => {
    const wrap = el("div", "cat-field");
    const label = el("label", "cat-label");
    const input = el("input", "field cat-input");
    input.type = "text";
    input.id = `cat-answer-${i}`;
    input.maxLength = 40;
    input.autocomplete = "off";
    input.enterKeyHint = i === COUNT - 1 ? "done" : "next";
    label.htmlFor = input.id;
    wrap.append(label, input);
    form.appendChild(wrap);
    return { label, input };
  });
  const foot = el("div", "cat-foot");
  const progress = el("p", "text-muted cat-progress");
  const doneButton = button("I'm done", "btn btn-primary cat-done");
  foot.append(progress, doneButton);
  form.appendChild(foot);
  const watch = el("ol", "cat-watch card");
  const watchNote = el("p", "room-note text-muted");
  const main = el("div", "cat-main stack");
  main.append(form, watch, watchNote);
  write.append(side, main);

  // Judging and the result: every answer under its category.
  const judge = el("div", "stack");
  const help = el("p", "text-muted");
  const groups = el("div", "stack");
  const tally = el("p", "room-note text-muted");
  const confirm = button("Finished judging", "btn btn-primary room-wide");
  const next = button("Show the scores", "btn btn-primary room-wide");
  judge.append(help, groups, tally, confirm, next);
  container.append(top, write, judge);

  const clockdown = countdown(clock);
  const saver = createSaver({ send: (answers, done) => move({ turn: 1, answers, done }) });
  let current = null;
  let done = false;
  let filled = false; // the fields hold the stored answers
  let rows = null; // of the judging list, by "category:player"
  let told = "";

  const answers = () => fields.map((f) => f.input.value);
  const showDone = () => {
    for (const f of fields) f.input.readOnly = done;
    setText(doneButton, done ? "Keep editing" : "I'm done");
    doneButton.classList.toggle("btn-primary", !done);
  };
  const showProgress = () => setText(progress, progressText(answers(), current.ready));

  fields.forEach((f, i) => {
    f.input.addEventListener("input", () => {
      saver.edit(answers(), done);
      showProgress();
    });
    f.input.addEventListener("change", () => saver.flush());
    f.input.addEventListener("keydown", (event) => {
      if (event.key !== "Enter" || event.isComposing) return;
      event.preventDefault();
      (fields[i + 1]?.input ?? doneButton).focus();
    });
  });
  doneButton.addEventListener("click", (event) => {
    if (event.detail > 1) return;
    done = !done;
    showDone();
    saver.edit(answers(), done);
    saver.flush();
  });
  confirm.addEventListener("click", (event) => event.detail > 1 || move({ turn: 2, confirm: !current.youReady }));
  next.addEventListener("click", (event) => event.detail > 1 || move({ turn: 3, next: true }));

  function buildRows(state) {
    rows = new Map();
    current.categories.forEach((category, c) => {
      const section = el("section", "card cat-group");
      section.appendChild(el("h4", "", category));
      const list = el("ul", "cat-list");
      for (const a of current.answers[c]) {
        const item = el("li", "cat-answer");
        const who = el("div", "cat-who");
        const chip = playerChip(state, a.player, a.name);
        const text = el("p", "cat-text", a.text);
        who.append(chip, text);
        const status = el("p", "cat-status text-muted");
        const challenge = button("Challenge", "btn cat-challenge");
        challenge.addEventListener("click", (event) => {
          if (event.detail > 1) return;
          const now = current.answers[c].find((x) => x.player === a.player);
          move({ turn: 2, challenge: { category: c, player: a.player, on: !now.challenged } });
        });
        item.append(who, status, challenge);
        list.appendChild(item);
        rows.set(`${c}:${a.player}`, { item, status, challenge });
      }
      if (!current.answers[c].length) list.appendChild(el("li", "text-muted", "Nobody wrote anything."));
      section.appendChild(list);
      groups.appendChild(section);
    });
  }

  function updateWrite(view, playing) {
    form.hidden = !playing;
    watch.hidden = playing;
    watchNote.hidden = playing;
    view.categories.forEach((category, i) => {
      setText(fields[i].label, category);
      fields[i].input.placeholder = `${view.letter}…`;
    });
    if (!playing) {
      if (!watch.firstChild) for (const c of view.categories) watch.appendChild(el("li", "", c));
      setText(watchNote, `${view.ready} of ${view.players} are done.`);
      return;
    }
    if (!filled) {
      // Only once: after that the fields are ahead of the server.
      filled = true;
      done = view.youReady;
      fields.forEach((f, i) => (f.input.value = view.yourAnswers[i]));
      showDone();
    }
    saver.deadline(view.secondsLeft);
    saver.sync(view.yourAnswers, view.youReady);
    showProgress();
  }

  function updateJudge(view, state) {
    const playing = state.you.playing;
    const judging = view.phase === "judge";
    if (!rows) buildRows(state);
    setText(
      help,
      judging
        ? "Challenge an answer you do not accept. More than half of the other players removes it."
        : "Every answer left standing scores 10.",
    );
    view.answers.forEach((list, c) => {
      for (const a of list) {
        const row = rows.get(`${c}:${a.player}`);
        const out = a.status !== "ok";
        row.item.classList.toggle("cat-out", out);
        setText(row.status, statusLabel(a, view.phase));
        row.challenge.hidden = !judging || !playing || out || a.player === state.you.id;
        row.challenge.setAttribute("aria-pressed", String(a.challenged));
        setText(row.challenge, a.challenged ? "✓ Challenged" : "Challenge");
        row.challenge.setAttribute("aria-label", `Challenge ${nameOf(state, a.player, a.name)}'s answer ${a.text}`);
      }
    });
    setText(tally, judging ? confirmedText(view) : "");
    tally.hidden = !judging;
    confirm.hidden = !judging || !playing;
    setText(confirm, view.youReady ? "Keep judging" : "Finished judging");
    confirm.classList.toggle("btn-primary", !view.youReady);
    next.hidden = judging || !playing;
  }

  return {
    update(view, state) {
      current = view;
      const writing = view.phase === "write";
      setText(title, TITLES[view.phase]);
      setText(letter, view.letter);
      clockdown.set(view.secondsLeft);
      write.hidden = !writing;
      judge.hidden = writing;
      if (writing) {
        updateWrite(view, state.you.playing);
      } else {
        saver.stop();
        updateJudge(view, state);
      }
      if (view.phase === told) return;
      told = view.phase;
      if (writing) announce(`Every answer starts with ${view.letter}.`);
      else if (view.phase === "judge") announce("Writing is over. Judge the answers.");
      else if (state.you.playing) announce(`Judging is over. ${keptCount(view.answers, state.you.id)} of your answers survived.`);
      else announce("Judging is over.");
    },
    destroy() {
      saver.stop();
      clockdown.stop();
    },
  };
}
