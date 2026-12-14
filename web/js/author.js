// The puzzle authoring page: wires the DOM to author-logic.js.
import {
  AUTHOR_GAMES,
  authHeaders,
  authorMessage,
  buildCrackTheBrackets,
  buildFindTheTheme,
  buildGroupTheWords,
  buildMiniCrossword,
  cleanToken,
  crosswordEntries,
  formValues,
  monthGrid,
  monthOf,
  monthTitle,
  nextOpenDate,
  parseBrackets,
  puzzlePath,
  shiftMonth,
  tokenStore,
  upcomingCount,
} from "./author-logic.js";
import { request } from "./shared/api.js";

const $ = (id) => document.getElementById(id);
const QUEUED_NOTE = "A puzzle is queued for this day. Edit it below; saving needs Replace ticked.";

function el(tag, className, text) {
  const node = document.createElement(tag);
  if (className) node.className = className;
  if (text !== undefined) node.textContent = text;
  return node;
}

function sessionStore() {
  try {
    return window.sessionStorage;
  } catch {
    return null;
  }
}

const tokens = tokenStore(sessionStore());
const state = {
  today: "",
  games: [], // [{slug, title, dates}]
  game: AUTHOR_GAMES[0],
  month: null,
  date: null, // the day being edited
  queued: false, // whether that day already has a puzzle
  read: null, // () => {puzzle, errors} for the open form
};

const gameData = () => state.games.find((g) => g.slug === state.game);
const queuedSet = () => new Set(gameData()?.dates || []);

// ---- API ----

async function api(path, init = {}) {
  const token = tokens.get();
  try {
    return await request(path, { ...init, headers: authHeaders(token, Boolean(init.body)) });
  } catch (err) {
    if (err.code === "unauthorized") lock(authorMessage("unauthorized"));
    throw err;
  }
}

async function loadQueue() {
  const body = await api("/api/author/queue");
  state.today = body.today;
  state.games = body.games.filter((g) => AUTHOR_GAMES.includes(g.slug));
  if (!state.month) state.month = monthOf(state.today);
}

// ---- unlock and lock ----

function lock(message = "") {
  tokens.clear();
  $("author-work").hidden = true;
  $("author-lock").hidden = true;
  $("author-unlock").hidden = false;
  $("author-unlock-status").textContent = message;
  $("author-token").focus();
}

async function unlock() {
  const status = $("author-unlock-status");
  status.textContent = "Checking…";
  try {
    await loadQueue();
  } catch (err) {
    if (err.code !== "unauthorized") {
      tokens.clear();
      status.textContent = authorMessage(err.code);
    }
    return;
  }
  status.textContent = "";
  $("author-unlock").hidden = true;
  $("author-work").hidden = false;
  $("author-lock").hidden = false;
  renderGames();
  renderCalendar();
}

$("author-unlock").addEventListener("submit", (e) => {
  e.preventDefault();
  const input = $("author-token");
  const token = cleanToken(input.value);
  input.value = "";
  if (!token) {
    $("author-unlock-status").textContent = "A token is 24 to 256 characters, with no spaces.";
    return;
  }
  tokens.set(token);
  unlock();
});

$("author-lock").addEventListener("click", () => lock("Locked."));

// ---- game picker and calendar ----

function renderGames() {
  const box = $("author-games");
  box.textContent = "";
  for (const g of state.games) {
    const b = el("button", "btn author-game", g.title);
    b.type = "button";
    b.setAttribute("aria-pressed", String(g.slug === state.game));
    b.addEventListener("click", () => {
      state.game = g.slug;
      state.date = null;
      renderGames();
      renderCalendar();
      renderEditor();
    });
    box.appendChild(b);
  }
}

function dayLabel(cell) {
  const when = new Date(`${cell.date}T12:00:00Z`).toLocaleDateString("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    timeZone: "UTC",
  });
  return `${when}${cell.today ? ", today" : ""}: ${cell.queued ? "queued" : "open"}`;
}

function renderCalendar() {
  const queued = queuedSet();
  $("author-cal-title").textContent = monthTitle(state.month);
  const body = $("author-days");
  body.textContent = "";
  for (const week of monthGrid(state.month, queued, state.today)) {
    const row = el("tr");
    for (const cell of week) {
      const td = el("td");
      if (cell) {
        const classes = ["author-day", cell.queued ? "is-queued" : "is-open"];
        if (cell.today) classes.push("is-today");
        if (cell.date === state.date) classes.push("is-selected");
        if (cell.past) {
          // Past days are the archive: shown, not editable.
          const span = el("span", [...classes, "is-past"].join(" "), String(cell.day));
          span.setAttribute("aria-label", dayLabel(cell));
          td.appendChild(span);
        } else {
          const b = el("button", classes.join(" "), String(cell.day));
          b.type = "button";
          b.setAttribute("aria-label", dayLabel(cell));
          if (cell.date === state.date) b.setAttribute("aria-current", "date");
          b.addEventListener("click", () => openDay(cell.date));
          td.appendChild(b);
        }
      }
      row.appendChild(td);
    }
    body.appendChild(row);
  }
  const g = gameData();
  const next = nextOpenDate(queued, state.today);
  const upcoming = g ? upcomingCount(g.dates, state.today) : 0;
  $("author-summary").textContent =
    `${upcoming} ${upcoming === 1 ? "puzzle" : "puzzles"} queued from today on.` +
    (next ? ` Next open day: ${next}.` : "");
}

$("author-prev").addEventListener("click", () => {
  state.month = shiftMonth(state.month, -1);
  renderCalendar();
});
$("author-next").addEventListener("click", () => {
  state.month = shiftMonth(state.month, 1);
  renderCalendar();
});

// ---- the editor ----

let fieldId = 0;

/** A labelled input or textarea; returns the control. */
function field(parent, label, { value = "", multiline = false, hint = "", mono = false, maxLength = 0 } = {}) {
  const id = `author-f${++fieldId}`;
  const wrap = el("div", "author-field");
  const lab = el("label", "author-label", label);
  lab.htmlFor = id;
  const input = el(multiline ? "textarea" : "input", `field${mono ? " text-mono" : ""}`);
  input.id = id;
  input.value = value;
  input.spellcheck = false;
  if (!multiline) input.type = "text";
  if (maxLength) input.maxLength = maxLength;
  wrap.append(lab, input);
  if (hint) {
    const h = el("p", "text-muted author-hint", hint);
    h.id = `${id}-hint`;
    input.setAttribute("aria-describedby", h.id);
    wrap.appendChild(h);
  }
  parent.appendChild(wrap);
  return input;
}

const upper = (input) => input.addEventListener("input", () => {
  const at = input.selectionStart;
  input.value = input.value.toUpperCase();
  input.setSelectionRange(at, at);
});

function groupTheWordsForm(box, values) {
  const groups = values.map((g, i) => {
    const set = el("fieldset", "stack author-set");
    set.appendChild(el("legend", "", `Group ${i + 1} (${["blue, easiest", "green", "orange", "purple, hardest"][i]})`));
    const name = field(set, "Name", { value: g.name, maxLength: 60 });
    const words = field(set, "Four words", { value: g.words, mono: true, hint: "Separated by spaces or commas; 2-12 letters each." });
    upper(words);
    box.appendChild(set);
    return { name, words };
  });
  return () => buildGroupTheWords(groups.map((g) => ({ name: g.name.value, words: g.words.value })));
}

function crackTheBracketsForm(box, values) {
  const text = field(box, "Sentence", {
    value: values.text,
    multiline: true,
    mono: true,
    maxLength: 600,
    hint: "Write each clue as [clue text=ANSWER|VARIANT]; clues can hold clues, at most four deep. 2-12 clues, at least one nested.",
  });
  text.rows = 5;
  const live = el("p", "text-muted");
  live.setAttribute("aria-live", "polite");
  box.appendChild(live);
  const show = () => {
    const { clues, errors } = parseBrackets(text.value);
    live.textContent = errors.length ? "" : `${clues.length} clues: ${clues.map((c) => c.answers[0]).join(", ")}`;
  };
  text.addEventListener("input", show);
  show();
  return () => buildCrackTheBrackets(text.value);
}

function findTheThemeForm(box, values) {
  const theme = field(box, "Theme", { value: values.theme, maxLength: 60 });
  const set = el("fieldset", "author-rows");
  set.appendChild(el("legend", "", "Grid, six letters per row"));
  const rows = values.rows.map((r, i) => {
    const input = field(set, `Row ${i + 1}`, { value: r, mono: true, maxLength: 6 });
    upper(input);
    return input;
  });
  box.appendChild(set);
  const words = field(box, "Hidden words", {
    value: values.words,
    mono: true,
    hint: "3-10 words of 3-12 letters, separated by spaces or commas. Each must be traceable through touching cells, diagonals included.",
  });
  upper(words);
  return () => buildFindTheTheme({ theme: theme.value, rows: rows.map((r) => r.value), words: words.value });
}

function miniCrosswordForm(box, values) {
  const set = el("fieldset", "author-rows");
  set.appendChild(el("legend", "", "Grid, five squares per row (# for black)"));
  const rows = values.rows.map((r, i) => {
    const input = field(set, `Row ${i + 1}`, { value: r, mono: true, maxLength: 5 });
    upper(input);
    return input;
  });
  box.appendChild(set);
  const clues = { across: { ...values.across }, down: { ...values.down } };
  const clueBox = el("div", "stack");
  box.appendChild(clueBox);
  const renderClues = () => {
    clueBox.textContent = "";
    const { across, down, errors } = crosswordEntries(rows.map((r) => r.value));
    if (errors.length) {
      clueBox.appendChild(el("p", "text-muted", "Fill in all five rows to write the clues."));
      return;
    }
    for (const [dir, list, title] of [["across", across, "Across"], ["down", down, "Down"]]) {
      const group = el("fieldset", "stack author-set");
      group.appendChild(el("legend", "", title));
      for (const e of list) {
        const input = field(group, `${e.num} ${title}: ${e.word}`, { value: clues[dir][e.num] || "", maxLength: 120 });
        input.addEventListener("input", () => {
          clues[dir][e.num] = input.value;
        });
      }
      clueBox.appendChild(group);
    }
  };
  for (const r of rows) r.addEventListener("change", renderClues);
  renderClues();
  return () => buildMiniCrossword(rows.map((r) => r.value), clues);
}

const FORMS = {
  "group-the-words": groupTheWordsForm,
  "crack-the-brackets": crackTheBracketsForm,
  "find-the-theme": findTheThemeForm,
  "mini-crossword": miniCrosswordForm,
};

function showErrors(errors) {
  const list = $("author-errors");
  list.textContent = "";
  for (const e of errors) list.appendChild(el("li", "", e));
}

function renderEditor(puzzle = null) {
  const box = $("author-fields");
  box.textContent = "";
  showErrors([]);
  $("author-save-status").textContent = "";
  const title = $("author-editor-title");
  if (!state.date) {
    title.textContent = "Pick a day";
    $("author-editor-note").textContent = "Choose today or a later day on the calendar.";
    $("author-replace-row").hidden = true;
    $("author-save").disabled = true;
    state.read = null;
    return;
  }
  title.textContent = `${gameData()?.title || ""} · ${state.date}`;
  $("author-editor-note").textContent = state.queued
    ? QUEUED_NOTE
    : "No puzzle yet for this day.";
  $("author-replace").checked = false;
  $("author-replace-row").hidden = !state.queued;
  state.read = FORMS[state.game](box, formValues(state.game, puzzle));
  $("author-save").disabled = false;
}

async function openDay(date) {
  state.date = date;
  state.queued = queuedSet().has(date);
  renderCalendar();
  let puzzle = null;
  if (state.queued) {
    $("author-editor-note").textContent = "Loading the queued puzzle…";
    try {
      puzzle = (await api(puzzlePath(state.game, date))).puzzle;
    } catch (err) {
      showErrors([authorMessage(err.code)]);
      return;
    }
    if (state.date !== date) return; // another day was picked meanwhile
  }
  renderEditor(puzzle);
  $("author-editor-title").focus();
}

$("author-editor").addEventListener("submit", async (e) => {
  e.preventDefault();
  if (!state.read || !state.date) return;
  const { puzzle, errors } = state.read();
  showErrors(errors);
  if (!puzzle) return;
  const replace = state.queued && $("author-replace").checked;
  if (state.queued && !replace) {
    showErrors([authorMessage("exists")]);
    return;
  }
  const status = $("author-save-status");
  const save = $("author-save");
  save.disabled = true;
  status.textContent = "Saving…";
  try {
    const res = await api(puzzlePath(state.game, state.date), {
      method: "PUT",
      body: JSON.stringify({ puzzle, replace }),
    });
    status.textContent = res.created ? `Saved. Queued for ${state.date}.` : `Replaced the puzzle for ${state.date}.`;
    await loadQueue();
    state.queued = true;
    $("author-editor-note").textContent = QUEUED_NOTE;
    $("author-replace").checked = false;
    $("author-replace-row").hidden = false;
    renderCalendar();
  } catch (err) {
    status.textContent = "";
    showErrors([authorMessage(err.code)]);
  } finally {
    save.disabled = false;
  }
});

// A token from earlier in this tab unlocks straight away.
if (tokens.get()) unlock();
else $("author-token").focus();
