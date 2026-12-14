// The Past puzzles page: wires the DOM to archive-logic.js.
import { archiveSections, daysText, playHref } from "./archive-logic.js";
import { request } from "./shared/api.js";

const $ = (id) => document.getElementById(id);
const RECENT = 7; // shown up front; older days are behind "Older puzzles"
const FAILED = "Could not load past puzzles. Reload to try again.";

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function dayList(days) {
  const list = el("ul", "archive-days");
  for (const day of days) {
    const item = el("li");
    const link = el("a", "btn archive-day", day.label);
    link.href = day.href;
    item.appendChild(link);
    list.appendChild(item);
  }
  return list;
}

function section({ slug, title, days }) {
  const item = el("li", "card stack archive-game");
  const head = el("div", "archive-head");
  const heading = el("h2", "", title);
  const today = el("a", "site-link", "Today's →");
  today.href = playHref(slug);
  today.setAttribute("aria-label", `Today's ${title}`);
  head.append(heading, today);
  item.append(head, el("p", "text-muted", daysText(days.length)));
  if (days.length > 0) item.appendChild(dayList(days.slice(0, RECENT)));
  if (days.length > RECENT) {
    const more = el("details", "archive-more");
    more.append(el("summary", "", "Older puzzles"), dayList(days.slice(RECENT)));
    item.appendChild(more);
  }
  return item;
}

async function show() {
  const status = $("archive-status");
  let sections;
  try {
    sections = archiveSections(await request("/api/archive"));
  } catch {
    status.textContent = FAILED;
    return;
  }
  const grid = $("archive-grid");
  grid.textContent = "";
  for (const data of sections) grid.appendChild(section(data));
  status.textContent = sections.length ? "" : FAILED;
}

show();
