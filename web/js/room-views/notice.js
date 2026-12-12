// A dead end with a way out: the room ended, the connection dropped, and so on.
// Issue #28 builds on this.
import { button, el } from "../shared/widgets.js";

/** `action` is an optional {label, run} button; there is always a way home. */
export function noticeView({ title, text = "", action = null }) {
  const node = el("section", "card stack");
  const heading = el("h2", "", title);
  node.appendChild(heading);
  if (text) node.appendChild(el("p", "text-muted", text));
  const row = el("div", "row");
  if (action) {
    const go = button(action.label, "btn btn-primary");
    go.addEventListener("click", action.run);
    row.appendChild(go);
  }
  const home = el("a", "btn", "All games");
  home.href = "/";
  row.appendChild(home);
  node.appendChild(row);
  return { node, heading };
}
