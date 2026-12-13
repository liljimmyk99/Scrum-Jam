// The "Solve together / In a room" toggle. Styled by .mode-toggle in css/chrome.css.
import { MODES, tabLabel } from "../hub-logic.js";

/**
 * Fill `container` with one aria-pressed button per mode. `onSelect(id)` runs
 * on every selection, including select() calls.
 */
export function createModeToggle(container, onSelect) {
  let selected = MODES[0].id;
  const buttons = new Map();

  function select(id) {
    selected = id;
    for (const [mode, button] of buttons) button.setAttribute("aria-pressed", String(mode === id));
    onSelect(id);
  }

  for (const mode of MODES) {
    const button = document.createElement("button");
    button.type = "button";
    button.textContent = tabLabel(mode.id, null);
    button.setAttribute("aria-pressed", String(mode.id === selected));
    button.addEventListener("click", () => select(mode.id));
    buttons.set(mode.id, button);
    container.appendChild(button);
  }

  return {
    select,
    selected: () => selected,
    /** counts is {solo, room}; null leaves that button without a number. */
    setCounts(counts) {
      for (const [mode, button] of buttons) button.textContent = tabLabel(mode, counts[mode]);
    },
  };
}
