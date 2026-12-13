// Small DOM pieces shared by the game pages. Text only ever goes through
// textContent.
import { formatElapsed } from "./format.js";

/** A new element with an optional class and text. */
export function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

/** A button that does not submit anything. */
export function button(label, className = "btn") {
  const b = el("button", className, label);
  b.type = "button";
  return b;
}

/** A mouse click or tap must not leave focus behind, or Enter presses it again. */
export function keepFocus(node) {
  node.addEventListener("mousedown", (e) => e.preventDefault());
}

export async function copyText(text) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    // Fall back below (insecure context, permission denied, old browser).
  }
  const focused = document.activeElement;
  const ta = document.createElement("textarea");
  ta.value = text;
  ta.setAttribute("readonly", "");
  ta.className = "sr-only";
  document.body.appendChild(ta);
  ta.select();
  let ok = false;
  try {
    ok = document.execCommand("copy");
  } catch {
    ok = false;
  }
  ta.remove();
  focused?.focus?.();
  return ok;
}

/** The "Copy result" button. `shareEl` shows the text if copying fails. */
export function wireCopy(copyButton, copiedEl, shareEl, getText) {
  let timer = null;
  copyButton.addEventListener("click", async () => {
    const text = getText();
    const ok = await copyText(text);
    copiedEl.textContent = ok ? "Copied" : "Could not copy. Select the text below.";
    shareEl.textContent = ok ? "" : text;
    shareEl.hidden = ok;
    clearTimeout(timer);
    timer = setTimeout(() => {
      copiedEl.textContent = "";
    }, 3000);
  });
}

/** The closable How to play panel. Escape closes it. */
export function wireHelp(panel, toggle, closeButton) {
  const set = (open) => {
    panel.hidden = !open;
    toggle.setAttribute("aria-expanded", String(open));
  };
  const close = () => {
    if (!panel.hidden) {
      set(false);
      toggle.focus();
    }
  };
  toggle.addEventListener("click", () => set(panel.hidden));
  closeButton.addEventListener("click", close);
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") close();
  });
}

/** The optional count-up timer, off by default. */
export function wireTimer(toggle, label, display) {
  let startedAt = null;
  let handle = null;
  const tick = () => {
    display.textContent = formatElapsed(startedAt === null ? 0 : (Date.now() - startedAt) / 1000);
  };
  toggle.addEventListener("click", () => {
    const on = display.hidden;
    toggle.setAttribute("aria-pressed", String(on));
    label.textContent = on ? "on" : "off";
    display.hidden = !on;
  });
  tick();
  return {
    /** Start counting; later calls do nothing. */
    start() {
      if (startedAt !== null) return;
      startedAt = Date.now();
      handle = setInterval(tick, 1000);
      tick();
    },
    stop() {
      if (handle !== null) clearInterval(handle);
      handle = null;
      if (startedAt !== null) tick();
    },
  };
}

/**
 * Physical keyboard input. `handler(key)` gets e.key and returns true if it
 * used it. Modified keys are left alone, typing in a text field is left to the
 * field, and Enter on a focused button or link clicks it as usual.
 */
export function onKey(handler) {
  document.addEventListener("keydown", (e) => {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const t = e.target;
    if (t instanceof HTMLInputElement || t instanceof HTMLTextAreaElement) return;
    const onControl = t instanceof HTMLButtonElement || t instanceof HTMLAnchorElement;
    if (onControl && (e.key === "Enter" || e.key === " ")) return;
    if (handler(e.key, e)) {
      e.preventDefault();
      // Typing again: the next Enter submits. A control with its own tabindex
      // (a crossword square) keeps focus, as the game moves it.
      if (onControl && !t.hasAttribute("tabindex")) t.blur();
    }
  });
}

/**
 * An on-screen keyboard. `rows` is a list of rows of keys; a key is a string,
 * or {label, value, wide, name}. Returns a Map from value to button.
 */
export function buildKeyboard(container, rows, press) {
  container.textContent = "";
  container.classList.add("kb");
  const keys = new Map();
  for (const row of rows) {
    const rowEl = el("div", "kb-row");
    for (const spec of row) {
      const k = typeof spec === "string" ? { label: spec, value: spec } : spec;
      const b = button(k.label, k.wide ? "btn kb-key kb-key-wide" : "btn kb-key");
      b.dataset.key = k.value;
      b.setAttribute("aria-label", k.name || k.value);
      b.addEventListener("click", () => press(k.value));
      keys.set(k.value, b);
      rowEl.appendChild(b);
    }
    container.appendChild(rowEl);
  }
  keepFocus(container);
  return keys;
}
