// The scores. Deliberately plain: issue #29 replaces it with the designed final
// scoreboard, with Play again and Pick a different game.
import { highlightLines } from "../room-logic.js";
import { el } from "../shared/widgets.js";

export function resultsView() {
  const node = el("section", "card stack");
  const heading = el("h2", "", "Final scores");
  const scores = el("ol", "room-scores");
  const highlights = el("ul", "room-scores");
  node.append(heading, scores, highlights);
  return {
    node,
    heading,
    update(state) {
      scores.textContent = "";
      for (const s of state.results.scores) {
        const name = s.id === state.you.id ? `${s.name} (you)` : s.name;
        scores.appendChild(el("li", "", `${name}: ${s.points}`));
      }
      highlights.textContent = "";
      for (const line of highlightLines(state.results)) highlights.appendChild(el("li", "text-muted", line));
    },
  };
}
