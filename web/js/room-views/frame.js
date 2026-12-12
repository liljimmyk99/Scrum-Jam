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
  main.append(header, error, status, area);

  let current = null;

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
    announce(message) {
      status.textContent = message;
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
