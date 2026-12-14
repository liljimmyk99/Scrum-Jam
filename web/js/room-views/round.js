// The round: loads the game's renderer and passes it every snapshot.
//
// The renderer contract, for js/rooms/<slug>.js:
//
//   export const messages = { some_code: "..." };   // optional: its move errors
//   export function mount(container, { move, announce }) {
//     return { update(view, state), destroy() };    // destroy is optional
//   }
//   export function setup(container, info) {         // only if the game info
//     return { options() };                          // has `setup`: the host's
//   }                                                // choices, in the lobby
//
// mount is called once per round, update after every change. `view` is the
// game's own per-player view; `state` is the whole snapshot (state.you.playing
// is false for watchers). move(object) sends a move. Patch the DOM in update
// rather than rebuilding it, so focus and half-typed input survive, and write
// text with textContent only. setup is called once in the host's lobby with
// state.game.setup; start then sends options() as the start message's options.
import { focusLost, isSlug } from "../room-logic.js";
import { el } from "../shared/widgets.js";

export function roundView({ slug, move, announce, fail, addMessages }) {
  const node = el("section", "stack room-round");
  const heading = el("h2", "", "Round in progress");
  const watching = el("p", "card", "You joined after it started, or were away when it did. You're in the next one.");
  watching.hidden = true;
  const container = el("div", "stack");
  node.append(heading, watching, container);

  let renderer = null;
  let latest = null;
  let destroyed = false;
  const draw = () => {
    if (!renderer || !latest) return;
    const hadFocus = container.contains(document.activeElement);
    renderer.update(latest.view, latest);
    // The focused control may just have gone: do not leave focus on the page.
    if (hadFocus && focusLost(document.activeElement)) {
      heading.tabIndex = -1;
      heading.focus();
    }
  };

  (async () => {
    try {
      if (!isSlug(slug)) throw new Error("bad slug");
      const game = await import(`../rooms/${slug}.js`);
      if (destroyed) return;
      addMessages(game.messages || {});
      renderer = game.mount(container, { move, announce });
      draw();
    } catch {
      fail("Could not load this game. Reload to try again.");
    }
  })();

  return {
    node,
    heading,
    update(state) {
      latest = state;
      watching.hidden = state.you.playing;
      const title = state.you.playing ? "Round in progress" : "Watching this round";
      if (heading.textContent !== title) heading.textContent = title;
      draw();
    },
    destroy() {
      destroyed = true;
      renderer?.destroy?.();
    },
  };
}
