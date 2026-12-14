// Puzzle authoring: the calendar, the token store and each game's checks.
// Pure: no DOM. The checks mirror the Go validators in internal/games/<g> so
// most mistakes are caught before saving; the server is still the judge (it
// also checks the worksafe list, which is not shipped to the browser).

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const MONTHS = [
  "January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December",
];

/** The games with hand-written puzzles, in page order. */
export const AUTHOR_GAMES = ["group-the-words", "crack-the-brackets", "find-the-theme", "mini-crossword"];

/** Author messages for the server's error codes. */
export const AUTHOR_MESSAGES = {
  unauthorized: "That token was not accepted.",
  rate_limited: "Too many requests. Wait a minute and try again.",
  invalid_puzzle: "The server refused this puzzle: it does not pass the game's checks.",
  not_worksafe: "A word in this puzzle is on the worksafe denylist.",
  exists: "There is already a puzzle on that day. Tick Replace to overwrite it.",
  date_out_of_range: "Puzzles can only be written for today or a later day (up to three years ahead).",
  invalid_date: "That is not a valid date.",
  not_found: "Authoring is not available.",
  network: "Could not reach the server.",
};

/** The message for a server error code. */
export function authorMessage(code) {
  return AUTHOR_MESSAGES[code] || "Something went wrong. Try again.";
}

// ---- dates and the calendar ----

/** True for a real calendar date written YYYY-MM-DD. */
export function validDate(s) {
  if (typeof s !== "string" || !DATE_RE.test(s)) return false;
  const [y, m, d] = s.split("-").map(Number);
  const t = new Date(Date.UTC(y, m - 1, d));
  return t.getUTCFullYear() === y && t.getUTCMonth() === m - 1 && t.getUTCDate() === d;
}

const pad = (n) => String(n).padStart(2, "0");

/** YYYY-MM-DD for a year, a month (1-12) and a day. */
export function isoDate(year, month, day) {
  return `${String(year).padStart(4, "0")}-${pad(month)}-${pad(day)}`;
}

/** The {year, month} that date (YYYY-MM-DD) falls in. */
export function monthOf(date) {
  const [y, m] = date.split("-").map(Number);
  return { year: y, month: m };
}

/** The month `by` months after {year, month} (negative for earlier). */
export function shiftMonth({ year, month }, by) {
  const n = year * 12 + (month - 1) + by;
  return { year: Math.floor(n / 12), month: (n % 12) + 1 };
}

/** "December 2026". */
export function monthTitle({ year, month }) {
  return `${MONTHS[month - 1]} ${year}`;
}

/**
 * The weeks (Sunday first) of a month, each a list of 7 cells: null outside
 * the month, else {date, day, queued, past, today}. `queued` is a Set of dates.
 */
export function monthGrid({ year, month }, queued, today) {
  const first = new Date(Date.UTC(year, month - 1, 1)).getUTCDay();
  const days = new Date(Date.UTC(year, month, 0)).getUTCDate();
  const cells = Array(first).fill(null);
  for (let day = 1; day <= days; day++) {
    const date = isoDate(year, month, day);
    cells.push({ date, day, queued: queued.has(date), past: date < today, today: date === today });
  }
  while (cells.length % 7) cells.push(null);
  const weeks = [];
  for (let i = 0; i < cells.length; i += 7) weeks.push(cells.slice(i, i + 7));
  return weeks;
}

/** The first date on or after `today` with no puzzle, looking `limit` days ahead. */
export function nextOpenDate(queued, today, limit = 1100) {
  const [y, m, d] = today.split("-").map(Number);
  for (let i = 0; i < limit; i++) {
    const t = new Date(Date.UTC(y, m - 1, d + i));
    const date = isoDate(t.getUTCFullYear(), t.getUTCMonth() + 1, t.getUTCDate());
    if (!queued.has(date)) return date;
  }
  return null;
}

/** How many of the dates are today or later. */
export function upcomingCount(dates, today) {
  return dates.filter((d) => d >= today).length;
}

// ---- the token ----

const TOKEN_KEY = "scrumjam:author-token";

/**
 * The author token. `storage` is sessionStorage, or null if it is unusable;
 * the token is then held only until the page is left. Never put in a URL.
 */
export function tokenStore(storage) {
  let memory = null;
  return {
    get() {
      if (memory) return memory;
      try {
        return (storage && storage.getItem(TOKEN_KEY)) || null;
      } catch {
        return null;
      }
    },
    set(token) {
      memory = token;
      try {
        storage.setItem(TOKEN_KEY, token);
      } catch {
        // held in memory only
      }
    },
    clear() {
      memory = null;
      try {
        storage.removeItem(TOKEN_KEY);
      } catch {
        // nothing was stored
      }
    },
  };
}

/** A token as typed, or null if it cannot be one (24-256 visible ASCII). */
export function cleanToken(s) {
  const t = String(s ?? "").trim();
  return /^[\x21-\x7e]{24,256}$/.test(t) ? t : null;
}

/** Request headers carrying the token, plus JSON for a body. */
export function authHeaders(token, json = false) {
  const h = { Authorization: `Bearer ${token}` };
  if (json) h["Content-Type"] = "application/json";
  return h;
}

/** The author API path for a game and date (both checked). */
export function puzzlePath(game, date) {
  if (!AUTHOR_GAMES.includes(game) || !validDate(date)) throw new Error("bad game or date");
  return `/api/author/puzzles/${game}/${date}`;
}

// ---- shared helpers ----

/** Upper-cased words from text split on spaces and commas. */
export function wordList(text) {
  return String(text ?? "")
    .toUpperCase()
    .split(/[\s,]+/)
    .filter(Boolean);
}

const blank = (s) => String(s ?? "").trim() === "";

// ---- Group the Words ----

const GTW_WORD = /^[A-Z]{2,12}$/;

/**
 * Group the Words from four {name, words} (words as typed). Returns
 * {puzzle, errors}; puzzle is null when there are errors.
 */
export function buildGroupTheWords(groups) {
  const errors = [];
  const seen = new Set();
  const out = [];
  if (!Array.isArray(groups) || groups.length !== 4) return { puzzle: null, errors: ["There must be four groups."] };
  groups.forEach((g, i) => {
    const n = i + 1;
    const name = String(g.name ?? "").trim();
    const words = Array.isArray(g.words) ? g.words.map((w) => String(w).trim().toUpperCase()) : wordList(g.words);
    if (!name) errors.push(`Group ${n} needs a name.`);
    else if (name.length > 60) errors.push(`Group ${n}'s name is over 60 characters.`);
    if (words.length !== 4) errors.push(`Group ${n} needs exactly four words (it has ${words.length}).`);
    for (const w of words) {
      if (!GTW_WORD.test(w)) errors.push(`Group ${n}: "${w}" must be 2-12 letters A-Z.`);
      else if (seen.has(w)) errors.push(`"${w}" is used twice.`);
      seen.add(w);
    }
    out.push({ name, words });
  });
  return errors.length ? { puzzle: null, errors } : { puzzle: { groups: out }, errors };
}

// ---- Crack the Brackets ----

const CTB_ANSWER = /^[A-Z0-9][A-Z0-9 '-]*$/;
const normalize = (s) => s.toUpperCase().replace(/[^A-Z0-9]/g, "");

/**
 * Parses Crack the Brackets text ("[clue=ANSWER|VARIANT]", nested) as the
 * server does. Returns {clues: [{answers, depth}], errors}.
 */
export function parseBrackets(text) {
  const errors = [];
  const clues = [];
  if (typeof text !== "string" || text === "") return { clues, errors: ["Write the sentence."] };
  if (text.length > 600) errors.push(`The text is ${text.length} characters; the most is 600.`);
  let rest = text;
  let nested = false;
  const parts = (depth) => {
    let count = 0;
    for (;;) {
      const i = rest.search(/[[\]=]/);
      if (i < 0) {
        if (depth > 0) throw new Error("A clue is missing its closing ] or its =ANSWER.");
        rest = "";
        return count;
      }
      if (i > 0) count++;
      const sep = rest[i];
      rest = rest.slice(i + 1);
      if (sep === "=" && depth > 0) return count;
      if (sep === "]") throw new Error("A ] comes before its clue's =ANSWER.");
      if (sep === "=") throw new Error("An = is outside any clue.");
      if (depth === 4) throw new Error("Clues nest at most four deep.");
      nested = nested || depth > 0;
      const inner = parts(depth + 1);
      const end = rest.indexOf("]");
      if (end < 0) throw new Error("A clue is missing its closing ].");
      if (inner === 0) throw new Error("A clue has no text before its =.");
      clues.push({ answers: rest.slice(0, end).split("|"), depth: depth + 1 });
      rest = rest.slice(end + 1);
      count++;
    }
  };
  try {
    parts(0);
  } catch (e) {
    return { clues, errors: [...errors, e.message] };
  }
  if (clues.length < 2 || clues.length > 12) errors.push(`There are ${clues.length} clues; use 2 to 12.`);
  if (!nested) errors.push("At least one clue must sit inside another.");
  const owner = new Map();
  clues.forEach((c, id) => {
    if (c.answers.length > 8) errors.push(`A clue has ${c.answers.length} answers; the most is 8.`);
    for (const a of c.answers) {
      const n = normalize(a);
      if (!CTB_ANSWER.test(a) || a.length > 40 || n.length > 20) {
        errors.push(`"${a}" must be capitals, digits, spaces, ' or -, starting with a letter or digit (at most 20 letters).`);
      } else if (owner.has(n) && owner.get(n) !== id) {
        errors.push(`"${a}" answers two clues.`);
      }
      owner.set(n, id);
    }
  });
  return { clues, errors };
}

/** Crack the Brackets from its text. Returns {puzzle, errors}. */
export function buildCrackTheBrackets(text) {
  const { errors } = parseBrackets(text);
  return errors.length ? { puzzle: null, errors } : { puzzle: { text }, errors };
}

// ---- Find the Theme ----

const FTT_SIZE = 6;
const FTT_ROW = /^[A-Z]{6}$/;
const FTT_WORD = /^[A-Z]{3,12}$/;

/** One way to trace word through neighboring cells of grid, or null. */
export function tracePath(grid, word) {
  const used = new Set();
  const path = [];
  const walk = (r, c) => {
    const k = r * FTT_SIZE + c;
    if (r < 0 || r >= FTT_SIZE || c < 0 || c >= FTT_SIZE || used.has(k) || grid[r][c] !== word[path.length]) return false;
    used.add(k);
    path.push(k);
    if (path.length === word.length) return true;
    for (let dr = -1; dr <= 1; dr++) {
      for (let dc = -1; dc <= 1; dc++) {
        if (walk(r + dr, c + dc)) return true;
      }
    }
    path.pop();
    used.delete(k);
    return false;
  };
  for (let r = 0; r < FTT_SIZE; r++) {
    for (let c = 0; c < FTT_SIZE; c++) {
      if (walk(r, c)) return path;
    }
  }
  return null;
}

/** Find the Theme from {theme, rows, words} (rows a list, words as typed). */
export function buildFindTheTheme({ theme, rows, words }) {
  const errors = [];
  const t = String(theme ?? "").trim();
  const grid = (rows || []).map((r) => String(r).trim().toUpperCase());
  const list = Array.isArray(words) ? words.map((w) => String(w).trim().toUpperCase()) : wordList(words);
  if (!t) errors.push("Give the theme.");
  else if (t.length > 60) errors.push("The theme is over 60 characters.");
  const gridOK = grid.length === FTT_SIZE && grid.every((r) => FTT_ROW.test(r));
  grid.forEach((r, i) => {
    if (!FTT_ROW.test(r)) errors.push(`Row ${i + 1} must be exactly six letters A-Z.`);
  });
  if (list.length < 3 || list.length > 10) errors.push(`There are ${list.length} words; use 3 to 10.`);
  const seen = new Set();
  for (const w of list) {
    if (!FTT_WORD.test(w)) errors.push(`"${w}" must be 3-12 letters A-Z.`);
    else if (seen.has(w)) errors.push(`"${w}" is listed twice.`);
    else if (gridOK && !tracePath(grid, w)) errors.push(`"${w}" cannot be traced in the grid.`);
    seen.add(w);
  }
  return errors.length ? { puzzle: null, errors } : { puzzle: { theme: t, grid, words: list }, errors };
}

// ---- Mini Crossword ----

const MC_SIZE = 5;
const MC_ROW = /^[A-Z#]{5}$/;

/**
 * The numbered entries of a 5x5 grid (rows of A-Z and #), numbered as the
 * server does. Returns {across, down, errors}; entries are {num, row, col,
 * len, word}.
 */
export function crosswordEntries(rows) {
  const grid = (rows || []).map((r) => String(r).trim().toUpperCase());
  const errors = [];
  if (grid.length !== MC_SIZE || !grid.every((r) => MC_ROW.test(r))) {
    grid.forEach((r, i) => {
      if (!MC_ROW.test(r)) errors.push(`Row ${i + 1} must be five characters, letters A-Z or # for a black square.`);
    });
    if (grid.length !== MC_SIZE) errors.push("The grid has five rows.");
    return { across: [], down: [], errors };
  }
  const open = (r, c) => r >= 0 && r < MC_SIZE && c >= 0 && c < MC_SIZE && grid[r][c] !== "#";
  const entry = (num, r, c, dr, dc) => {
    let word = "";
    while (open(r + word.length * dr, c + word.length * dc)) word += grid[r + word.length * dr][c + word.length * dc];
    return { num, row: r, col: c, len: word.length, word };
  };
  const across = [];
  const down = [];
  let num = 0;
  for (let r = 0; r < MC_SIZE; r++) {
    for (let c = 0; c < MC_SIZE; c++) {
      if (!open(r, c)) continue;
      const a = !open(r, c - 1) && open(r, c + 1);
      const d = !open(r - 1, c) && open(r + 1, c);
      if (!open(r, c - 1) && !open(r, c + 1) && !open(r - 1, c) && !open(r + 1, c)) {
        errors.push(`The square in row ${r + 1}, column ${c + 1} touches no other open square.`);
      }
      if (!a && !d) continue;
      num++;
      if (a) across.push(entry(num, r, c, 0, 1));
      if (d) down.push(entry(num, r, c, 1, 0));
    }
  }
  if (!across.length || !down.length) errors.push("The grid needs at least one across and one down entry.");
  return { across, down, errors };
}

/**
 * Mini Crossword from rows and clues ({across: {num: clue}, down: {...}});
 * clues for numbers not in the grid are dropped. Returns {puzzle, errors}.
 */
export function buildMiniCrossword(rows, clues) {
  const { across, down, errors } = crosswordEntries(rows);
  if (errors.length) return { puzzle: null, errors };
  const pick = (list, given, dir) => {
    const out = {};
    for (const e of list) {
      const clue = String((given && given[e.num]) ?? "").trim();
      if (!clue) errors.push(`${e.num} ${dir} (${e.word}) needs a clue.`);
      else if (clue.length > 120) errors.push(`${e.num} ${dir}'s clue is over 120 characters.`);
      else if (clue.toUpperCase().split(/[^A-Z]+/).includes(e.word)) {
        errors.push(`${e.num} ${dir}'s clue gives away ${e.word}.`);
      }
      out[String(e.num)] = clue;
    }
    return out;
  };
  const a = pick(across, clues && clues.across, "Across");
  const d = pick(down, clues && clues.down, "Down");
  const grid = rows.map((r) => String(r).trim().toUpperCase());
  return errors.length ? { puzzle: null, errors } : { puzzle: { rows: grid, across: a, down: d }, errors };
}

// ---- loading a saved puzzle back into a form ----

/** The form values for a saved puzzle of game (missing parts left empty). */
export function formValues(game, puzzle) {
  const p = puzzle && typeof puzzle === "object" ? puzzle : {};
  switch (game) {
    case "group-the-words": {
      const groups = Array.isArray(p.groups) ? p.groups : [];
      return Array.from({ length: 4 }, (_, i) => ({
        name: String(groups[i]?.name ?? ""),
        words: Array.isArray(groups[i]?.words) ? groups[i].words.join(" ") : "",
      }));
    }
    case "crack-the-brackets":
      return { text: String(p.text ?? "") };
    case "find-the-theme":
      return {
        theme: String(p.theme ?? ""),
        rows: Array.from({ length: FTT_SIZE }, (_, i) => String((p.grid || [])[i] ?? "")),
        words: Array.isArray(p.words) ? p.words.join(" ") : "",
      };
    case "mini-crossword":
      return {
        rows: Array.from({ length: MC_SIZE }, (_, i) => String((p.rows || [])[i] ?? "")),
        across: { ...(p.across || {}) },
        down: { ...(p.down || {}) },
      };
    default:
      return null;
  }
}
