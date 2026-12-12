// The page frame every game shares: header, How to play, timer, messages and
// the ending panel. A game page is <main class="game" id="game"></main> plus a
// script that calls createShell and startDaily.
import { ApiError, fetchPuzzle, fetchToday, postMove } from "./api.js";
import { errorMessage } from "./format.js";
import { getStorage, loadState, saveState } from "./storage.js";
import { button, el, keepFocus, wireCopy, wireHelp, wireTimer } from "./widgets.js";

/**
 * Build the frame. `help` is a list of paragraphs for How to play. Returns:
 *  - area: the element the game draws in
 *  - timer: {start(), stop()}
 *  - showError(message), announce(message) (screen readers), clear with ""
 *  - showEnding({headline, share, detail, focus}): `share` is the Copy result
 *    text, `detail` an optional element (the revealed answer), `focus` moves
 *    focus to the headline (pass false when restoring a finished game)
 */
export function createShell({ title, help, wide = false }) {
  const main = document.getElementById("game");
  main.textContent = "";
  if (wide) main.classList.add("game-wide");

  const header = el("header", "game-header");
  const back = el("a", "game-back", "← All games");
  back.href = "/";
  const titleRow = el("div", "row");
  titleRow.append(el("h1", "game-title", title), el("span", "game-tag", "Today's puzzle"));
  const tools = el("div", "row");
  const helpToggle = button("How to play");
  helpToggle.setAttribute("aria-expanded", "false");
  helpToggle.setAttribute("aria-controls", "help");
  const timerToggle = button("Timer: ");
  timerToggle.setAttribute("aria-pressed", "false");
  const timerLabel = el("span", "", "off");
  timerToggle.appendChild(timerLabel);
  const timerDisplay = el("span", "game-timer text-mono");
  timerDisplay.hidden = true;
  keepFocus(helpToggle);
  keepFocus(timerToggle);
  tools.append(helpToggle, timerToggle, timerDisplay);
  header.append(back, titleRow, tools);

  const helpPanel = el("section", "card stack");
  helpPanel.id = "help";
  helpPanel.hidden = true;
  helpPanel.setAttribute("aria-label", "How to play");
  helpPanel.appendChild(el("h2", "", "How to play"));
  for (const paragraph of help) helpPanel.appendChild(el("p", "", paragraph));
  helpPanel.appendChild(el("p", "text-muted", "Everyone gets the same puzzle each day."));
  const helpClose = button("Close");
  helpPanel.appendChild(helpClose);

  const error = el("p", "game-error");
  error.setAttribute("role", "alert");
  const status = el("p", "sr-only");
  status.setAttribute("role", "status");
  status.setAttribute("aria-live", "polite");

  const area = el("div", "game-area");

  const ending = el("section", "card stack game-ending");
  ending.hidden = true;
  const headline = el("h2");
  headline.tabIndex = -1;
  const detail = el("div");
  const copyRow = el("div", "row");
  const copy = button("Copy result", "btn btn-primary");
  const copied = el("span", "game-copied");
  copied.setAttribute("role", "status");
  copyRow.append(copy, copied);
  const shareEl = el("pre", "game-share");
  shareEl.hidden = true;
  const nextRow = el("div", "row");
  const another = el("a", "btn", "Play another");
  another.href = "/";
  const spin = button("Spin for a new game", "btn btn-accent");
  spin.disabled = true;
  nextRow.append(another, spin);
  ending.append(headline, detail, copyRow, shareEl, nextRow, el("p", "text-muted", "The wheel is coming soon."));

  main.append(header, helpPanel, error, status, area, ending);

  wireHelp(helpPanel, helpToggle, helpClose);
  const timer = wireTimer(timerToggle, timerLabel, timerDisplay);
  let share = "";
  wireCopy(copy, copied, shareEl, () => share);

  return {
    area,
    timer,
    showError(message) {
      error.textContent = message;
    },
    announce(message) {
      status.textContent = message;
    },
    showEnding({ headline: text, share: result, detail: node = null, focus = true }) {
      share = result;
      headline.textContent = text;
      detail.textContent = "";
      if (node) detail.appendChild(node);
      ending.hidden = false;
      timer.stop();
      status.textContent = `${text}.`;
      if (focus) headline.focus();
    },
  };
}

/**
 * Load today's puzzle and any saved progress. `validate(data, puzzle)` returns
 * a clean copy of saved data or null. Returns null after showing an error, or
 * {date, puzzle, saved, save(data), move(body)}. `move` posts to the server,
 * shows any error and returns the reply or null; while one is in flight
 * further calls return null.
 */
export async function startDaily({ slug, shell, validate, messages = {} }) {
  const report = (err) => shell.showError(errorMessage(err instanceof ApiError ? err.code : "network", messages));
  let date;
  let puzzle;
  try {
    date = await fetchToday();
    puzzle = await fetchPuzzle(slug, date);
  } catch (err) {
    report(err);
    return null;
  }
  const storage = getStorage();
  const saved = loadState(storage, slug, date, (data) => validate(data, puzzle));
  let busy = false;
  return {
    date,
    puzzle,
    saved,
    save: (data) => saveState(storage, slug, date, data),
    async move(body) {
      if (busy) return null;
      busy = true;
      shell.showError("");
      try {
        return await postMove(slug, date, body);
      } catch (err) {
        report(err);
        return null;
      } finally {
        busy = false;
      }
    },
  };
}
