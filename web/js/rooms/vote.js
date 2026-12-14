// Team vote: one daily puzzle on one shared board; each turn everyone votes
// on a guess and the favourite is played (internal/games/vote). The boards
// and the host's choices are in daily-boards.js, shared with Race.
import { el } from "../shared/widgets.js";
import { countdown, loadStyle, nameOf, playerChip, setText } from "./common.js";
import { hostChoices, makeBoard } from "./daily-boards.js";
import { puzzleLabel } from "./daily-logic.js";
import { defaultOptions, lastTurnRows, lastTurnText, secondsLabel, statusLine, tallyRows, turnNews, votedLine } from "./vote-logic.js";

export const messages = {
  invalid_options: "Pick a game, a day and a turn time from the lists.",
  no_puzzle: "There is no puzzle for that game on that day. Pick another day.",
  too_late: "That turn has closed.",
  wrong_turn: "That turn has closed. Vote again for this one.",
  invalid_guess: "That guess is not valid.",
  not_in_word_list: "Not in the word list.",
  not_equation: "That is not a true equation.",
  already_guessed: "The team already tried that.",
  game_over: "The game is over.",
};

/**
 * The host's choices in the lobby. `info` is the game info's setup. Returns
 * {options()}, what start sends.
 */
export function setup(container, info) {
  loadStyle("vote");
  const chosen = defaultOptions(info);
  const times = info.seconds.map((s) => ({ value: String(s), label: secondsLabel(s) }));
  const pick = hostChoices(container, info, { prefix: "vote", timeLabel: "Time per turn", times, time: chosen.seconds });
  return { options: () => ({ game: pick.game(), date: pick.date(), seconds: pick.time() }) };
}

export function mount(container, { move, announce }) {
  loadStyle("vote");
  const layout = el("div", "vote");
  const main = el("div", "stack vote-main");
  const top = el("div", "room-status");
  const label = el("span");
  const turn = el("span", "text-mono vote-turn");
  const clock = el("span", "text-mono vote-clock");
  top.append(label, turn, clock);
  const status = el("p", "room-note");
  const boardBox = el("div", "stack");

  const last = el("section", "card stack vote-last");
  const lastText = el("p");
  const lastList = el("ul", "room-list-plain vote-options");
  last.append(el("h3", "", "Last turn"), lastText, lastList);

  const answer = el("section", "card stack vote-answer");
  const answerList = el("ul", "room-list-plain text-mono");
  answer.append(el("h3", "", "The answer"), answerList);
  main.append(top, status, boardBox, answer, last);

  const aside = el("aside", "card stack vote-side");
  const votedText = el("p", "text-muted");
  const tally = el("ul", "room-list-plain vote-options");
  tally.setAttribute("aria-label", "Votes this turn");
  const empty = el("p", "text-muted", "No votes yet.");
  const who = el("ul", "room-list-plain vote-who");
  who.setAttribute("aria-label", "Who has voted");
  aside.append(el("h4", "", "Votes this turn"), votedText, tally, empty, el("h4", "", "Team"), who);
  layout.append(main, aside);
  container.append(layout);

  const timer = countdown(clock);
  let board = null;
  let current = 1;
  let previous = null;
  let told = "";

  const optionRow = (row, total) => {
    const item = el("li", "stack vote-option");
    const head = el("div", "room-status");
    head.append(el("span", "text-mono vote-guess", row.text), el("span", "text-muted", row.label));
    const bar = el("progress", "room-meter");
    bar.max = Math.max(1, total);
    bar.value = row.count ?? 0;
    bar.setAttribute("aria-hidden", "true");
    item.append(head, bar);
    if (row.voters) item.appendChild(el("span", "text-muted vote-voters", row.voters));
    return item;
  };

  return {
    update(view, state) {
      current = view.turn;
      if (!board) {
        const play = (action) => move({ turn: current, action });
        board = makeBoard(boardBox, { game: view.game, board: view.board, play, verb: "Vote", rowsLabel: "The team's guesses" });
        if (!board) setText(boardBox, "This page cannot show that game. Reload to try again.");
      }
      const players = state.players.filter((p) => p.playing);
      const name = (id) => nameOf(state, id);
      setText(label, puzzleLabel(view));
      setText(turn, view.over ? "" : `Turn ${view.turn}`);
      timer.set(view.over ? 0 : view.secondsLeft);
      setText(status, statusLine(view));
      board?.update(view.team, { player: Boolean(view.you), open: Boolean(view.you) && !view.over });

      answer.hidden = !view.answer;
      answerList.textContent = "";
      for (const line of view.answer ?? []) answerList.appendChild(el("li", "", line));

      last.hidden = !view.last;
      setText(lastText, lastTurnText(view.last, view.game, name));
      lastList.textContent = "";
      const lastRows = lastTurnRows(view.last, view.game, name);
      const lastTotal = lastRows.reduce((n, r) => n + r.count, 0);
      for (const row of lastRows) lastList.appendChild(optionRow(row, lastTotal));

      setText(votedText, votedLine(view, players.length));
      tally.textContent = "";
      const rows = tallyRows(view);
      for (const row of rows) tally.appendChild(optionRow(row, players.length));
      empty.hidden = view.over || rows.length > 0;

      who.textContent = "";
      const voted = new Set(view.voted);
      for (const p of players) {
        const item = el("li", "vote-person");
        item.append(playerChip(state, p.id, p.name), el("span", "text-muted", view.over ? "" : voted.has(p.id) ? "Voted" : "Thinking"));
        who.appendChild(item);
      }

      const said = turnNews(previous, view, name).join(" ");
      if (said && said !== told) announce(said);
      told = said || told;
      previous = view;
    },
    destroy: timer.stop,
  };
}
