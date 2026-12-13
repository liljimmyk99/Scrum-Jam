// The frame around every room view: header, error line, screen reader
// announcements and the area views are swapped into. Text only goes through
// textContent.
//
// A view is {node, heading, bare?, update?(state), destroy?()}. A bare view
// brings its own top bar, so the frame's header is hidden.
import { el } from "../shared/widgets.js";

export function createFrame(main) {
  main.textContent = "";
  const header = el("header", "game-header");
  const back = el("a", "game-back", "← All games");
  back.href = "/";
  const titleRow = el("div", "row");
  const title = el("h1", "game-title", "Room");
  const tag = el("span", "game-tag");
  tag.hidden = true;
  const role = el("span", "text-muted room-role");
  titleRow.append(title, tag, role);
  header.append(back, titleRow);

  const error = el("p", "game-error");
  error.setAttribute("role", "alert");
  const status = el("p", "sr-only");
  status.setAttribute("role", "status");
  status.setAttribute("aria-live", "polite");
  const area = el("div", "room-area");
  // Over the last screen while reconnecting. A bare view hides the header, so
  // this has its own way home.
  const offline = el("div", "card row room-offline");
  offline.hidden = true;
  const offlineText = el("p", "room-offline-text");
  const home = el("a", "btn", "All games");
  home.href = "/";
  offline.append(offlineText, home);
  main.append(header, offline, error, status, area);

  let current = null;
  let focused = null; // what had focus when the screen was frozen
  let pending = []; // announcements of this tick

  return {
    setTitle(text, label = "") {
      title.textContent = text;
      tag.textContent = label;
      tag.hidden = !label;
      document.title = `${text} · Scrum Jam`;
    },
    setRole(text) {
      role.textContent = text;
    },
    showError(message) {
      error.textContent = message;
    },
    /** Messages sent in the same tick are read together, none lost. */
    announce(message) {
      if (pending.push(message) > 1) return;
      queueMicrotask(() => {
        status.textContent = pending.filter(Boolean).join(" ");
        pending = [];
      });
    },
    /**
     * A message shows the notice and makes the view inert; "" removes it. It
     * is not a live region: announce it once with announce().
     */
    setReconnecting(message) {
      if (message) {
        offlineText.textContent = message;
        if (!offline.hidden) return;
        focused = area.contains(document.activeElement) ? document.activeElement : null;
        area.inert = true;
        offline.hidden = false;
      } else if (!offline.hidden) {
        offline.hidden = true;
        area.inert = false;
        if (focused?.isConnected) focused.focus();
        focused = null;
      }
    },
    /** Swap in a view. After the first one, focus follows to its heading. */
    show(view) {
      const first = current === null;
      current?.destroy?.();
      current = view;
      error.textContent = "";
      header.hidden = Boolean(view.bare);
      area.textContent = "";
      area.appendChild(view.node);
      if (!first && view.heading) {
        view.heading.tabIndex = -1;
        view.heading.focus();
      }
    },
  };
}
