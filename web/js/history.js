// The Team history page: wires the DOM to history-logic.js.
import { formatDate, playHref } from "./archive-logic.js";
import { dayText, groupByDay, resultText, streakText } from "./history-logic.js";
import { fetchHistory } from "./shared/api.js";

const $ = (id) => document.getElementById(id);
const FAILED = "Could not load the team history. Reload to try again.";
const OFF = "Team history is not turned on for this server.";
const EMPTY = "Nothing yet. Finish a daily puzzle and it shows up here.";

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function resultItem(entry, today) {
  const item = el("li", "history-result");
  const link = el("a", "", entry.title);
  link.href = playHref(entry.game, entry.date === today ? null : entry.date);
  const outcome = el("span", "history-outcome");
  outcome.appendChild(el("span", entry.solved ? "history-solved" : "text-muted", resultText(entry)));
  if (!entry.onDay) outcome.appendChild(el("span", "history-later", "Played later, not in the streak"));
  item.append(link, outcome);
  return item;
}

function dayCard(day, today) {
  const card = el("li", "card stack");
  const head = el("div", "history-head");
  head.append(
    el("h2", "", day.date === today ? "Today" : formatDate(day.date, { weekday: true })),
    el("span", "text-muted", dayText(day)),
  );
  const list = el("ul", "history-results");
  for (const entry of day.entries) list.appendChild(resultItem(entry, today));
  card.append(head, list);
  return card;
}

async function show() {
  const status = $("history-status");
  let body;
  try {
    body = await fetchHistory();
  } catch {
    status.textContent = FAILED;
    return;
  }
  if (!body || body.enabled !== true) {
    status.textContent = OFF;
    return;
  }
  const streak = $("history-streak");
  streak.textContent = streakText(body.streaks ? body.streaks.team : 0) || "No streak right now.";
  streak.hidden = false;
  const days = groupByDay(body.results);
  const list = $("history-days");
  list.textContent = "";
  for (const day of days) list.appendChild(dayCard(day, body.today));
  status.textContent = days.length ? "" : EMPTY;
}

show();
