// The final scores: winner, ranked rows and highlights, with Play again and
// Pick a different game for the host. Built once and then patched, so focus
// survives each snapshot and the controls follow a change of host.
import { avatarIndex, highlightLines, hostName, initial, otherGames, rankRows, winnerSummary } from "../room-logic.js";
import { button, el } from "../shared/widgets.js";

/** Only touch changed text, so screen readers do not repeat it. */
function set(target, text) {
  if (target.textContent !== text) target.textContent = text;
}

function scoreRow(row) {
  const item = el("li", row.winner ? "room-row room-row-winner" : "room-row");
  const color = avatarIndex(row.id);
  const avatar = el("span", `room-avatar room-avatar-${color}`, initial(row.name));
  avatar.setAttribute("aria-hidden", "true");
  // Only a picture of the number beside it.
  const bar = el("progress", `room-meter room-bar-${color}`);
  bar.max = row.max;
  bar.value = row.value;
  bar.setAttribute("aria-hidden", "true");
  const points = el("span", "room-points text-mono", String(row.points));
  points.appendChild(el("span", "sr-only", row.points === 1 ? " point" : " points"));
  const name = el("span", "room-row-name", row.you ? `${row.name} (you)` : row.name);
  item.append(el("span", "text-mono text-muted", String(row.place)), avatar, name, bar, points);
  return item;
}

/**
 * The host's buttons. `again()` and `pick(slug)` send the message;
 * `loadGames()` resolves to the room games.
 */
function hostControls({ again, pick, loadGames }) {
  const node = el("div", "stack");
  const replay = button("Play again with this room", "btn btn-primary room-wide");
  // The second click of a double click would be refused as out of turn.
  replay.addEventListener("click", (event) => event.detail > 1 || again());
  const toggle = button("Pick a different game", "btn room-wide");
  toggle.setAttribute("aria-expanded", "false");
  toggle.hidden = true;
  const list = el("ul", "room-list-plain");
  list.setAttribute("aria-label", "Other games");
  list.hidden = true;
  const only = el("p", "text-muted");
  only.hidden = true;
  const hint = el("p", "text-muted", "Everyone stays in the room, so there is no new link to share.");
  node.append(replay, toggle, list, only, hint);

  let slug = "";
  let others = null; // until loaded
  let loading = false;

  const open = (on) => {
    list.hidden = !on;
    toggle.setAttribute("aria-expanded", String(on));
  };

  const load = async () => {
    if (loading) return false;
    loading = true;
    try {
      others = otherGames(await loadGames(), slug);
    } catch {
      toggle.hidden = false; // pressing it tries again
      return false;
    } finally {
      loading = false;
    }
    list.textContent = "";
    for (const game of others) {
      const item = el("li");
      const choose = button(game.title, "btn room-wide");
      choose.addEventListener("click", () => pick(game.slug));
      item.appendChild(choose);
      list.appendChild(item);
    }
    return true;
  };

  /** A button only if there is something to pick. */
  const settle = () => {
    toggle.hidden = others.length === 0;
    only.hidden = others.length > 0;
  };

  toggle.addEventListener("click", async () => {
    if (others) {
      open(list.hidden);
      return;
    }
    if (await load()) {
      settle();
      open(others.length > 0);
    }
  });

  return {
    node,
    async update(state) {
      slug = state.game.slug;
      set(only, `${state.game.title} is the only room game so far, so there is nothing else to pick.`);
      if (others === null && !loading && toggle.hidden && (await load())) settle();
    },
  };
}

export function resultsView(actions) {
  const node = el("div", "room-columns");
  const main = el("div", "stack room-main");
  const side = el("aside", "stack room-side");
  node.append(main, side);

  const intro = el("div");
  const eyebrow = el("p", "text-muted");
  const heading = el("h2", "room-winner");
  intro.append(eyebrow, heading);
  const watched = el("p", "card", "You were not in this round. You're in the next one.");
  watched.hidden = true;
  const board = el("ol", "room-board");
  board.setAttribute("aria-label", "Final scores");
  main.append(intro, watched, board);

  const highlights = el("section", "card stack");
  const lines = el("ul", "room-list-plain text-muted");
  highlights.append(el("h3", "", "Round highlights"), lines);

  const host = hostControls(actions);
  const waiting = el("section", "card stack");
  const who = el("p", "text-muted");
  waiting.append(el("h3", "", "Waiting for the host"), who);
  side.append(highlights, host.node, waiting);

  return {
    node,
    heading,
    update(state) {
      const summary = winnerSummary(state.results.scores, state.you.id);
      set(eyebrow, summary.eyebrow);
      set(heading, summary.headline);
      watched.hidden = state.you.playing;

      board.textContent = "";
      for (const row of rankRows(state.results.scores, state.you.id)) board.appendChild(scoreRow(row));

      lines.textContent = "";
      for (const line of highlightLines(state.results)) lines.appendChild(el("li", "", line));
      highlights.hidden = state.results.highlights.length === 0;

      host.node.hidden = !state.you.host;
      waiting.hidden = state.you.host;
      set(who, `${hostName(state)} can start another round. Keep this tab open.`);
      if (state.you.host) host.update(state);
    },
  };
}
