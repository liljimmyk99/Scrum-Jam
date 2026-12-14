// Race mode: the same daily puzzle for everyone, on their own screen, with a
// live leaderboard (internal/games/race). The host's choices are made in the
// lobby through setup(); the boards are in daily-boards.js, shared with Team vote.
import { el } from "../shared/widgets.js";
import { countdown, loadStyle, nameOf, playerChip, setText } from "./common.js";
import { hostChoices, makeBoard } from "./daily-boards.js";
import { puzzleLabel } from "./daily-logic.js";
import { defaultOptions, finishNews, minutesLabel, standingText, statusLine } from "./race-logic.js";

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

/**
 * The host's choices in the lobby. `info` is the game info's setup. Returns
 * {options()}, what start sends.
 */
export function setup(container, info) {
  loadStyle("race");
  const chosen = defaultOptions(info);
  const times = info.minutes.map((m) => ({ value: String(m), label: minutesLabel(m) }));
  const pick = hostChoices(container, info, { prefix: "race", timeLabel: "Time limit", times, time: chosen.minutes });
  return { options: () => ({ game: pick.game(), date: pick.date(), minutes: pick.time() }) };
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
      const playing = Boolean(view.you) && !view.over && view.you.status === "playing";
      board?.update(view.you, { player: Boolean(view.you), open: playing });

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
