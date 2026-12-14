// The host's lobby: the link to share, who is in, how the game plays and Start.
// Built once and then patched, so focus survives each snapshot. Everyone else
// gets waiting.js.
import { avatarIndex, initial, isSlug } from "../room-logic.js";
import { button, el, wireCopy } from "../shared/widgets.js";

/** One row of the player list, shared with the waiting screen. */
export function playerRow(player, you) {
  const row = el("li", "room-player");
  const avatar = el("span", `room-avatar room-avatar-${avatarIndex(player.id)}`, initial(player.name));
  avatar.setAttribute("aria-hidden", "true");
  row.append(avatar, el("span", "room-player-name", player.name));
  if (player.id === you) row.appendChild(el("span", "room-badge", "You"));
  if (player.host) row.appendChild(el("span", "room-badge", "Host"));
  if (!player.connected) row.appendChild(el("span", "room-badge", "Away"));
  return row;
}

function panel(title) {
  const node = el("section", "card stack");
  const head = el("div", "room-panel-head");
  head.appendChild(el("h3", "", title));
  node.appendChild(head);
  return { node, head };
}

/**
 * `link` is the room's address; `start(options)` asks the server to start.
 * A game whose info has `setup` gets its renderer's setup() here (see
 * round.js), and start sends what its options() returns.
 */
export function lobbyView({ link, start, addMessages }) {
  const node = el("div", "room-columns");
  const main = el("div", "stack room-main");
  const side = el("aside", "stack room-side");
  node.append(main, side);

  const intro = el("div", "stack");
  const heading = el("h2", "", "Paste this link in the call chat");
  intro.append(heading, el("p", "text-muted", "Anyone who opens it lands in this room. They type a name and they are in."));

  const linkBox = el("div", "card row room-link");
  const copy = button("Copy link", "btn btn-primary");
  const copied = el("span", "game-copied");
  copied.setAttribute("role", "status");
  const fallback = el("pre", "game-share");
  fallback.hidden = true;
  linkBox.append(el("span", "room-url text-mono", link), copy, copied, fallback);
  wireCopy(copy, copied, fallback, () => link);

  const people = panel("In the room");
  const count = el("span", "text-muted");
  people.head.appendChild(count);
  const list = el("ul", "room-players");
  people.node.append(list, el("p", "text-muted", "Late joiners can watch the round in progress."));
  main.append(intro, linkBox, people.node);

  const how = panel("How it plays");
  const steps = el("ol", "room-steps");
  how.node.appendChild(steps);
  const choices = el("div", "stack");
  choices.hidden = true;
  how.node.appendChild(choices);
  let chooser = null; // the renderer's setup, once loaded
  let setupFor = "";
  const loadSetup = async (game) => {
    setupFor = game.slug;
    try {
      if (!isSlug(game.slug)) throw new Error("bad slug");
      const mod = await import(`../rooms/${game.slug}.js`);
      addMessages(mod.messages || {});
      chooser = mod.setup(choices, game.setup);
      choices.hidden = false;
    } catch {
      choices.hidden = false;
      choices.textContent = "Could not load the choices, so the game's defaults are used.";
    }
  };

  const startButton = button("Start the round", "btn btn-primary room-wide");
  // The second click of a double click would be refused as out of turn.
  startButton.addEventListener("click", (event) => event.detail > 1 || start(chooser?.options()));
  const note = el("p", "text-muted room-note");
  how.node.append(startButton, note);
  side.appendChild(how.node);

  let howTo = "";

  return {
    node,
    heading,
    update(state) {
      count.textContent = `${state.players.length} joined`;
      list.textContent = "";
      for (const p of state.players) list.appendChild(playerRow(p, state.you.id));
      const joined = state.game.howTo.join("\n");
      if (joined !== howTo) {
        howTo = joined;
        steps.textContent = "";
        for (const step of state.game.howTo) steps.appendChild(el("li", "", step));
      }
      if (state.game.setup && setupFor !== state.game.slug) loadSetup(state.game);
      startButton.disabled = !state.canStart;
      note.textContent = `Needs at least ${state.game.minPlayers} players. Only the host can start.`;
    },
  };
}
