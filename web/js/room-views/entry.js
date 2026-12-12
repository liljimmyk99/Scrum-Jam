// The ways into a room: the host naming themselves to create one, and a
// visitor with the link naming themselves to join. The join view is the
// minimum; issue #27 replaces it with the designed Join screen.
import { el } from "../shared/widgets.js";

/**
 * A heading, some text and a name form. `submit(name)` returns a promise that
 * rejects if it failed; it shows its own error.
 */
function nameForm({ heading, lines = [], action, submit }) {
  const node = el("section", "card stack room-entry");
  const title = el("h2", "", heading);
  node.appendChild(title);
  for (const line of lines) node.appendChild(el("p", "text-muted", line));
  const form = el("form", "stack");
  const label = el("label", "room-label", "Your name");
  label.htmlFor = "name";
  const input = el("input", "field room-name");
  input.id = "name";
  input.type = "text";
  input.maxLength = 20;
  input.required = true;
  input.autocomplete = "nickname";
  const hint = el("p", "text-muted", "Shown to the room. No account needed.");
  hint.id = "name-hint";
  input.setAttribute("aria-describedby", hint.id);
  const go = el("button", "btn btn-primary room-wide", action);
  go.type = "submit";
  form.append(label, input, hint, go);
  node.appendChild(form);
  form.addEventListener("submit", async (e) => {
    e.preventDefault();
    const name = input.value.trim();
    if (!name || go.getAttribute("aria-disabled") === "true") return;
    go.setAttribute("aria-disabled", "true");
    try {
      await submit(name);
    } catch {
      go.removeAttribute("aria-disabled");
    }
  });
  return { node, heading: title };
}

export function createView(game, submit) {
  return nameForm({ heading: "Start a room", lines: [game.blurb], action: "Create the room", submit });
}

/** `summary` is the GET /api/rooms/{code} body. */
export function joinView(summary, submit) {
  const n = summary.players.length;
  const lines = [summary.game.blurb, `${n} ${n === 1 ? "person" : "people"} already in.`];
  if (summary.phase !== "lobby") lines.push("A round is under way. You will watch until the next one.");
  return nameForm({ heading: "Join the room", lines, action: "Join the room", submit });
}
