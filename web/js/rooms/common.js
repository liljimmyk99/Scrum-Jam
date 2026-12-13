// Pieces the room game renderers share. The renderer contract is in
// room-views/round.js.
import { avatarIndex, initial } from "../room-logic.js";
import { formatElapsed } from "../shared/format.js";
import { el } from "../shared/widgets.js";

/** Add /css/rooms/{slug}.css to the page, once. */
export function loadStyle(slug) {
  const href = `/css/rooms/${slug}.css`;
  if (document.querySelector(`link[href="${href}"]`)) return;
  const link = el("link");
  link.rel = "stylesheet";
  link.href = href;
  document.head.appendChild(link);
}

/** Only touch changed text, so screen readers do not repeat it. */
export function setText(node, text) {
  if (node.textContent !== text) node.textContent = text;
}

/**
 * A countdown shown as m:ss in `node`. Call set() with the view's secondsLeft
 * on every update (null or 0 hides it) and stop() from destroy().
 */
export function countdown(node) {
  let end = 0;
  let handle = null;
  const stop = () => {
    clearInterval(handle);
    handle = null;
  };
  const tick = () => {
    const left = Math.max(0, Math.ceil((end - Date.now()) / 1000));
    setText(node, `${formatElapsed(left)} left`);
    if (left === 0) stop();
  };
  return {
    set(secondsLeft) {
      stop();
      node.hidden = !secondsLeft;
      if (!secondsLeft) return;
      end = Date.now() + secondsLeft * 1000;
      handle = setInterval(tick, 250);
      tick();
    },
    stop,
  };
}

/** The name a player goes by now, or `fallback` if they have left. */
export function nameOf(state, id, fallback = "Someone") {
  return state.players.find((p) => p.id === id)?.name ?? fallback;
}

/** A small avatar and name, marked "(you)" for the reader. */
export function playerChip(state, id, fallback) {
  const name = nameOf(state, id, fallback);
  const chip = el("span", "room-chip");
  const avatar = el("span", `room-avatar room-avatar-${avatarIndex(id)}`, initial(name));
  avatar.setAttribute("aria-hidden", "true");
  chip.append(avatar, el("span", "room-player-name", id === state.you.id ? `${name} (you)` : name));
  return chip;
}
