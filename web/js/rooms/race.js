// Race mode: the same daily puzzle for everyone, on their own screen, with a
// live leaderboard (internal/games/race). The host's choices are made in the
// lobby through setup(); the boards are in race-boards.js.
import { request } from "../shared/api.js";
import { el } from "../shared/widgets.js";
import { countdown, loadStyle, nameOf, playerChip, setText } from "./common.js";
import { makeBoard } from "./race-boards.js";
import { dayChoices, defaultOptions, finishNews, minutesLabel, puzzleLabel, standingText, statusLine } from "./race-logic.js";

export const messages = {
  invalid_options: "Pick a game, a day and a time limit from the lists.",
  no_puzzle: "There is no puzzle for that game on that day. Pick another day.",
  too_late: "The race is over.",
  already_finished: "You have already finished.",
  invalid_guess: "That guess is not valid.",
  not_in_word_list: "Not in the word list.",
  not_equation: "That is not a true equation.",
  already_guessed: "You already tried that.",
  game_over: "You have already finished.",
};

function select(labelText, id) {
  const wrap = el("div", "stack race-choice");
  const label = el("label", "", labelText);
  label.htmlFor = id;
  const box = el("select", "field");
  box.id = id;
  wrap.append(label, box);
  return { wrap, box };
}

function fill(box, choices, value) {
  box.textContent = "";
  for (const c of choices) {
    const option = el("option", "", c.label);
    option.value = c.value;
    box.appendChild(option);
  }
  box.value = choices.some((c) => c.value === value) ? value : choices[0]?.value ?? "";
}

/**
 * The host's choices in the lobby. `info` is the game info's setup. Returns
 * {options()}, what start sends.
 */
export function setup(container, info) {
  loadStyle("race");
  const chosen = defaultOptions(info);
  const game = select("Daily game", "race-game");
  const day = select("Puzzle", "race-day");
  const minutes = select("Time limit", "race-minutes");
  const note = el("p", "text-muted", "Past days come from the archive. The answer is shown to everyone at the end.");
  container.append(game.wrap, day.wrap, minutes.wrap, note);

  fill(game.box, info.games.map((g) => ({ value: g.slug, label: g.title })), chosen.game);
  fill(minutes.box, info.minutes.map((m) => ({ value: String(m), label: minutesLabel(m) })), String(chosen.minutes));
  let archive = null;
  const days = () => fill(day.box, dayChoices(archive, game.box.value), day.box.value);
  days();
  game.box.addEventListener("change", days);
  request("/api/archive")
    .then((body) => {
      archive = body;
      days();
    })
    .catch(() => {}); // today only

  return {
    options: () => ({ game: game.box.value, date: day.box.value, minutes: Number(minutes.box.value) }),
  };
}

export function mount(container, { move, announce }) {
  loadStyle("race");
  const layout = el("div", "race");
  const main = el("div", "stack race-main");
  const top = el("div", "room-status");
  const label = el("span");
  const clock = el("span", "text-mono race-clock");
  top.append(label, clock);
  const status = el("p", "room-note");
  const boardBox = el("div", "stack");
  const answer = el("section", "card stack race-answer");
  const answerList = el("ul", "room-list-plain text-mono");
  answer.append(el("h3", "", "The answer"), answerList);
  main.append(top, status, boardBox, answer);

  const aside = el("aside", "card stack race-board");
  const list = el("ol", "race-list");
  aside.append(el("h4", "", "Leaderboard"), list);
  layout.append(main, aside);
  container.append(layout);

  const timer = countdown(clock);
  let board = null;
  let previous = null;
  let told = "";

  return {
    update(view, state) {
      if (!board) {
        const play = (action) => move({ action });
        board = makeBoard(boardBox, { game: view.game, board: view.board, play });
        if (!board) setText(boardBox, "This page cannot show that game. Reload to try again.");
      }
      setText(label, puzzleLabel(view));
      timer.set(view.over ? 0 : view.secondsLeft);
      setText(status, statusLine(view, state.you.id));
      board?.update(view.you, view.over);

      answer.hidden = !view.answer;
      answerList.textContent = "";
      for (const line of view.answer ?? []) answerList.appendChild(el("li", "", line));

      list.textContent = "";
      view.standings.forEach((s, i) => {
        const row = el("li", `race-row race-${s.status}`);
        row.append(el("span", "text-mono text-muted", String(i + 1)), playerChip(state, s.id, s.name), el("span", "text-muted race-detail", standingText(s)));
        list.appendChild(row);
      });

      const news = finishNews(previous, view, (s) => nameOf(state, s.id, s.name));
      if (view.over && !previous?.over) news.push(`The race is over. The answer is ${(view.answer ?? []).join("; ")}.`);
      const said = news.join(" ");
      if (said && said !== told) announce(said);
      told = said || told;
      previous = view;
    },
    destroy: timer.stop,
  };
}
