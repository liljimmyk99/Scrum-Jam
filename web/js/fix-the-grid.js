// Fix the Grid page.
import { shareText } from "./shared/format.js";
import { createShell, startDaily } from "./shared/shell.js";
import { button, el, keepFocus } from "./shared/widgets.js";
import {
  CELLS,
  at,
  headline,
  isHole,
  shareSquares,
  shareSummary,
  step,
  tileClass,
  tileLabel,
  validate,
} from "./fix-the-grid-logic.js";

const TITLE = "Fix the Grid";
const shell = createShell({
  title: TITLE,
  wide: true,
  help: [
    "All the right letters are on the board, in the wrong places. Swap two tiles at a time until six common words read across and down.",
    "Pick a tile, then the tile to swap it with. You have 15 swaps. With a keyboard, move with Tab or the arrow keys and press Enter to pick.",
    "Green with a bar: right place. Orange with a dot: belongs in this row or column. Grey: belongs somewhere else.",
  ],
});

const board = el("div", "fix-board");
board.setAttribute("role", "group");
board.setAttribute("aria-label", "Letter grid: three words across and three down");

const counter = el("div", "card fix-counter");
const left = el("span", "fix-left text-mono");
const par = el("span", "text-muted");
counter.append(el("span", "text-muted", "Swaps left"), left, par);
const prompt = el("p", "fix-prompt");
const legend = el("ul", "fix-legend text-muted");
for (const [mark, text] of [
  ["g", "In the right place"],
  ["o", "Belongs in this row or column"],
  ["x", "Belongs somewhere else"],
]) {
  const item = el("li", "row");
  const swatch = el("span", `fix-swatch marked ${tileClass(mark)}`);
  swatch.setAttribute("aria-hidden", "true");
  item.append(swatch, el("span", "", text));
  legend.appendChild(item);
}
const side = el("div", "side");
side.append(counter, prompt, legend);
const split = el("div", "split");
split.append(board, side);
shell.area.appendChild(split);

const daily = await startDaily({
  slug: "fix-the-grid",
  shell,
  validate,
  messages: { invalid_swap: "That swap is not allowed.", game_over: "This game is already over." },
});
if (daily) run();
else split.hidden = true;

function run() {
  let swaps = daily.saved ? daily.saved.swaps : [];
  let reply = daily.saved ? daily.saved.reply : null;
  let picked = null;
  const over = () => reply !== null && reply.status !== "playing";
  const grid = () => (reply ? reply.grid : daily.puzzle.grid);
  const marks = () => (reply ? reply.marks : daily.puzzle.marks);

  // The tiles are built once and updated in place, so keyboard focus stays.
  const tiles = new Map();
  for (let i = 0; i < CELLS; i++) {
    if (isHole(i)) {
      board.appendChild(el("div"));
      continue;
    }
    const tile = button("", "tile fix-tile");
    keepFocus(tile);
    tile.addEventListener("click", () => pick(i));
    tile.addEventListener("keydown", (e) => {
      if (!e.key.startsWith("Arrow")) return;
      e.preventDefault();
      tiles.get(step(i, e.key)).focus();
    });
    tiles.set(i, tile);
    board.appendChild(tile);
  }

  function render() {
    for (const [i, tile] of tiles) {
      tile.textContent = at(grid(), i);
      tile.className = `tile fix-tile marked ${tileClass(at(marks(), i))}`;
      tile.setAttribute("aria-label", tileLabel(grid(), marks(), i));
      tile.setAttribute("aria-pressed", String(picked === i));
      tile.setAttribute("aria-disabled", String(over()));
    }
    left.textContent = String(reply ? reply.swapsLeft : daily.puzzle.swaps);
    par.textContent = `This grid can be fixed in ${daily.puzzle.par}.`;
    if (over()) prompt.textContent = reply.status === "won" ? "All six words are in place." : "No swaps left.";
    else if (picked === null) prompt.textContent = "Pick a tile to swap.";
    else prompt.textContent = `${at(grid(), picked)} is picked. Choose a tile to swap it with.`;
  }

  async function pick(i) {
    if (over()) return;
    shell.showError("");
    if (picked === null || picked === i) {
      picked = picked === i ? null : i;
      shell.timer.start();
      render();
      shell.announce(prompt.textContent);
      return;
    }
    if (at(grid(), i) === at(grid(), picked)) {
      shell.showError("Those two are the same letter.");
      return;
    }
    const next = [...swaps, [picked, i]];
    const answer = await daily.move({ swaps: next });
    if (!answer) return;
    swaps = next;
    reply = answer;
    picked = null;
    daily.save({ swaps, reply });
    render();
    if (over()) finish(true);
    else shell.announce(`Swapped. ${tileLabel(grid(), marks(), i)}. ${reply.swapsLeft} swaps left.`);
  }

  function solution() {
    const box = el("div", "stack");
    box.appendChild(el("p", "", "The words were:"));
    const small = el("pre", "fix-solution text-mono");
    small.textContent = reply.solution.map((row) => [...row].join(" ")).join("\n");
    box.appendChild(small);
    return box;
  }

  function finish(focus) {
    shell.showEnding({
      headline: headline(reply),
      share: shareText(TITLE, shareSummary(reply), shareSquares(reply.marks)),
      detail: reply.status === "lost" ? solution() : null,
      focus,
      result: { solved: reply.status === "won", score: reply.swapsLeft },
    });
  }

  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape" && picked !== null) {
      picked = null;
      render();
    }
  });

  render();
  if (over()) finish(false);
  else if (reply) shell.announce(`Restored ${swaps.length} earlier swaps.`);
}
