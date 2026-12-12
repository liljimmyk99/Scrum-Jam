// The Waiting screen: what everyone but the host sees in the lobby. Built once
// and then patched, so the change-name field keeps its focus and text.
import { hostName } from "../room-logic.js";
import { button, el } from "../shared/widgets.js";
import { nameField } from "./entry.js";
import { playerRow } from "./lobby.js";

/** `rename(name)` sends the new name; false if it could not be sent. */
export function waitingView({ rename }) {
  const node = el("section", "room-screen");

  const bar = el("div", "room-bar");
  const game = el("span", "room-bar-title");
  const code = el("span", "text-mono text-muted");
  bar.append(game, code);

  const intro = el("div", "stack");
  const heading = el("h1", "room-welcome");
  const waiting = el("p", "text-muted");
  intro.append(heading, waiting);

  const list = el("ul", "card room-players room-list");
  list.setAttribute("aria-label", "In the room");

  const tips = el("div", "card stack");
  const steps = el("ol", "room-steps");
  tips.append(el("h2", "room-subtitle", "While you wait"), el("p", "text-muted", "Keep this tab open and read how it plays."), steps);

  const foot = el("div", "room-foot");
  const change = button("Change name");
  change.setAttribute("aria-expanded", "false");
  const form = el("form", "stack room-wide");
  form.hidden = true;
  const { label, input } = nameField("rename", "New name");
  const save = el("button", "btn btn-primary", "Save name");
  save.type = "submit";
  const cancel = button("Cancel");
  const actions = el("div", "row");
  actions.append(save, cancel);
  form.append(label, input, actions);
  foot.append(change, form);
  node.append(bar, intro, list, tips, foot);

  let name = "";
  let howTo = "";

  const open = (on) => {
    form.hidden = !on;
    change.hidden = on;
    change.setAttribute("aria-expanded", String(on));
  };
  const close = () => {
    open(false);
    change.focus();
  };
  change.addEventListener("click", () => {
    input.value = name;
    open(true);
    input.select();
    input.focus();
  });
  cancel.addEventListener("click", close);
  form.addEventListener("keydown", (e) => {
    if (e.key === "Escape") close();
  });
  form.addEventListener("submit", (e) => {
    e.preventDefault();
    const next = input.value.trim();
    if (!next) return;
    if (next === name || rename(next)) close();
  });

  /** Only touch changed text, so screen readers do not repeat it. */
  const set = (target, text) => {
    if (target.textContent !== text) target.textContent = text;
  };

  return {
    node,
    heading,
    bare: true,
    update(state) {
      name = state.you.name;
      set(game, state.game.title);
      set(code, state.code);
      set(heading, `You're in, ${name}.`);
      set(waiting, `Waiting for ${hostName(state)} to start the round.`);
      list.textContent = "";
      for (const p of state.players) list.appendChild(playerRow(p, state.you.id));
      const joined = state.game.howTo.join("\n");
      if (joined !== howTo) {
        howTo = joined;
        steps.textContent = "";
        for (const step of state.game.howTo) steps.appendChild(el("li", "", step));
      }
    },
  };
}
