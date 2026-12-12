// The ways into a room: the host naming themselves to create one, and a
// visitor with the link naming themselves on the Join screen.
import { joinCopy, peopleIn } from "../room-logic.js";
import { el } from "../shared/widgets.js";

/** A name field with its label. `id` must be unique on the page. */
export function nameField(id, text, value = "") {
  const label = el("label", "room-label", text);
  label.htmlFor = id;
  const input = el("input", "field room-name");
  input.id = id;
  input.type = "text";
  input.maxLength = 20;
  input.required = true;
  input.autocomplete = "nickname";
  input.value = value;
  return { label, input };
}

/**
 * The form. `submit(name)` returns a promise that rejects if it failed; it
 * shows its own error.
 */
function nameForm({ action, value, submit }) {
  const form = el("form", "stack");
  const { label, input } = nameField("name", "Your name", value);
  const hint = el("p", "text-muted", "Shown to the room. No account needed.");
  hint.id = "name-hint";
  input.setAttribute("aria-describedby", hint.id);
  const go = el("button", "btn btn-primary room-wide", action);
  go.type = "submit";
  form.append(label, input, hint, go);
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
  return form;
}

export function createView(game, submit, name) {
  const node = el("section", "card stack room-entry");
  const heading = el("h2", "", "Start a room");
  node.append(heading, el("p", "text-muted", game.blurb), nameForm({ action: "Create the room", value: name, submit }));
  return { node, heading };
}

/** The app's four-color mark and name, linking home. */
function brand() {
  const link = el("a", "room-brand");
  link.href = "/";
  const mark = el("span", "room-mark");
  mark.setAttribute("aria-hidden", "true");
  for (let i = 0; i < 4; i++) mark.appendChild(el("span", `room-avatar-${i}`));
  link.append(mark, el("span", "", "Scrum Jam"));
  return link;
}

/** `summary` is the GET /api/rooms/{code} body. */
export function joinView(summary, submit, name) {
  const copy = joinCopy(summary);
  const node = el("section", "room-screen");
  const intro = el("div", "stack");
  const heading = el("h1", "", summary.game.title);
  intro.append(el("p", "text-muted room-invite", copy.invite), heading, el("p", "text-muted", summary.game.blurb));
  if (copy.note) intro.appendChild(el("p", "", copy.note));

  const foot = el("div", "room-foot text-muted");
  const room = el("span", "", "Room ");
  room.appendChild(el("span", "text-mono room-code", summary.code));
  foot.append(room, el("span", "", peopleIn(summary.players.length)));

  node.append(brand(), intro, nameForm({ action: copy.action, value: name, submit }), foot);
  return { node, heading, bare: true };
}
