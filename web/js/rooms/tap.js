// The demo game: one button (see internal/rooms/demo). The renderer contract is
// in room-views/round.js.
import { button, el } from "../shared/widgets.js";

export const messages = { already_tapped: "You already tapped." };

export function mount(container, { move, announce }) {
  const tap = button("Tap!", "btn btn-accent room-tap");
  const status = el("p", "room-note");
  container.append(tap, status);
  let canTap = false;
  let last = "";
  // aria-disabled rather than disabled, so the button keeps focus.
  tap.addEventListener("click", () => {
    if (canTap) move({ tap: true });
  });
  return {
    update(view, state) {
      tap.hidden = !state.you.playing; // watchers only see the count
      canTap = view.canTap;
      tap.setAttribute("aria-disabled", String(!canTap));
      const count = `${view.tapped} of ${view.total} tapped.`;
      const text = view.place ? `You tapped in place ${view.place}. ${count}` : count;
      status.textContent = text;
      if (view.place && text !== last) announce(text);
      last = text;
    },
  };
}
