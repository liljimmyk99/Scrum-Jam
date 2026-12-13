// Team Clues: two teams, one word grid (internal/games/teamclues).
import { button, el } from "../shared/widgets.js";
import { countdown, loadStyle, setText } from "./common.js";
import {
  COLOR_NAMES,
  clueProblem,
  hintText,
  lastText,
  leftText,
  progressText,
  roleText,
  rosterText,
  suggestLabel,
  tileAction,
  tileLabel,
  tileName,
} from "./team-clues-logic.js";

export const messages = {
  too_late: "That turn has moved on.",
  not_your_role: "Someone else does that now.",
  bad_clue: "A clue is one word of up to 24 characters, and a number from 1 to 9.",
  clue_on_grid: "That word is on the grid.",
  already_revealed: "That word is already revealed.",
};

export function mount(container, { move, announce }) {
  loadStyle("team-clues");
  let current = null;

  const top = el("div", "room-status");
  const turn = el("span");
  const clock = el("span", "text-mono");
  top.append(turn, clock);

  const score = el("div", "row clues-score");
  const pills = ["blue", "orange"].map((team) => {
    const pill = el("span", `clues-pill clues-team-${team}`);
    score.appendChild(pill);
    return pill;
  });

  const banner = el("section", "card clues-banner");
  const said = el("div");
  const by = el("p", "text-muted clues-by");
  const word = el("p", "clues-word");
  const wordText = el("span");
  const count = el("span", "text-mono clues-count");
  word.append(wordText, count);
  said.append(by, word);
  const progress = el("p", "text-muted");
  banner.append(said, progress);

  const last = el("p", "room-note");
  const role = el("p", "room-note text-muted");

  const form = el("form", "card clues-form");
  form.noValidate = true;
  const wordLabel = el("label", "room-label", "Clue (one word)");
  wordLabel.htmlFor = "clues-input";
  const input = el("input", "clues-input");
  input.id = "clues-input";
  input.maxLength = 24;
  input.autocomplete = "off";
  input.spellcheck = false;
  const numberLabel = el("label", "room-label", "Number of words");
  numberLabel.htmlFor = "clues-number";
  const number = el("select", "clues-input");
  number.id = "clues-number";
  for (let n = 1; n <= 9; n++) number.appendChild(el("option", "", String(n)));
  const send = el("button", "btn btn-primary", "Send clue");
  send.type = "submit";
  const problem = el("p", "clues-problem");
  problem.setAttribute("role", "alert");
  const wordField = el("div", "clues-field clues-field-word");
  wordField.append(wordLabel, input);
  const numberField = el("div", "clues-field");
  numberField.append(numberLabel, number);
  form.append(wordField, numberField, send, problem);
  form.addEventListener("submit", (event) => {
    event.preventDefault();
    const wrong = clueProblem(input.value, current.tiles);
    setText(problem, wrong);
    if (!wrong) move({ turn: current.turn, clue: input.value.trim(), count: Number(number.value) });
  });
  input.addEventListener("input", () => setText(problem, ""));

  const grid = el("div", "clues-grid");
  const tiles = Array.from({ length: 25 }, (_, i) => {
    const node = button("", "clues-tile");
    const text = el("span", "clues-tile-word");
    const label = el("span", "clues-tile-label");
    const idea = el("span", "clues-tile-idea");
    node.append(text, label, idea);
    node.addEventListener("click", (event) => {
      const action = tileAction(current);
      if (!action || current.tiles[i].color || event.detail > 1) return;
      move({ turn: current.turn, [action]: i });
    });
    grid.appendChild(node);
    return { node, text, label, idea };
  });

  const foot = el("div", "clues-foot");
  const hint = el("p", "text-muted");
  const end = button("End turn");
  end.addEventListener("click", (event) => event.detail > 1 || move({ turn: current.turn, end: true }));
  foot.append(hint, end);

  const rosters = el("div", "text-muted clues-rosters");
  const roster = [el("p"), el("p")];
  rosters.append(...roster);

  container.append(top, score, banner, last, role, form, grid, foot, rosters);

  const clockdown = countdown(clock);
  let shownTurn = 0;
  let told = "";

  return {
    update(view) {
      current = view;
      if (view.turn !== shownTurn) {
        shownTurn = view.turn;
        input.value = "";
        number.value = "1";
        setText(problem, "");
      }
      const over = view.phase === "over";
      setText(turn, over ? "Game over" : `Turn ${view.turn} of ${view.maxTurns}`);
      clockdown.set(view.secondsLeft);
      view.teams.forEach((team, i) => {
        setText(pills[i], leftText(team));
        setText(roster[i], rosterText(team));
      });

      const team = over ? view.winner || "neutral" : view.team;
      banner.className = `card clues-banner clues-team-${team}`;
      said.hidden = !view.clue || over;
      if (view.clue) {
        setText(by, `${COLOR_NAMES[view.team]} team's clue from ${view.clue.by}`);
        setText(wordText, view.clue.word);
        setText(count, ` ${view.clue.count}`);
      }
      setText(progress, progressText(view));
      setText(last, lastText(view.last));
      setText(role, roleText(view));
      form.hidden = !(view.phase === "clue" && view.role === "cluegiver" && view.yourTeam === view.team);

      const action = tileAction(view);
      view.tiles.forEach((tile, i) => {
        const { node, text, label, idea } = tiles[i];
        setText(text, tile.word);
        setText(label, tileLabel(tile));
        setText(idea, suggestLabel(tile));
        node.className = "clues-tile";
        if (tile.color) node.classList.add("clues-shown", `clues-team-${tile.color}`);
        else if (tile.key) node.classList.add("clues-key", `clues-team-${tile.key}`);
        // aria-disabled rather than disabled, so focus survives the turn.
        node.setAttribute("aria-disabled", String(!action || Boolean(tile.color)));
        node.setAttribute("aria-label", tileName(tile, action));
        if (action === "suggest" && !tile.color) node.setAttribute("aria-pressed", String(Boolean(tile.mine)));
        else node.removeAttribute("aria-pressed");
      });

      setText(hint, hintText(view));
      end.hidden = action !== "guess";
      foot.hidden = !hint.textContent && end.hidden;

      const news = [lastText(view.last), view.clue && !over ? `Clue: ${view.clue.word}, ${view.clue.count}.` : "", view.phase === "guess" ? "" : progressText(view)]
        .filter(Boolean)
        .join(" ");
      if (news !== told) announce(news);
      told = news;
    },
    destroy: () => clockdown.stop(),
  };
}
