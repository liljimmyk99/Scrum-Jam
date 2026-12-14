// Past puzzles: which day a game page plays, and the archive page's lists.
// Pure: no DOM. The server refuses future days too; this only keeps the page
// from asking.

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;
const SLUG_RE = /^[a-z0-9-]{1,40}$/;
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
const DAYS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];

/** Player messages for the codes pickDate returns (and not_found on a past day). */
export const ARCHIVE_MESSAGES = {
  invalid_date: "That is not a valid date. Pick a day from Past puzzles.",
  future: "That puzzle is not out yet.",
  not_found: "There is no puzzle for that day.",
};

function parts(s) {
  if (typeof s !== "string" || !DATE_RE.test(s)) return null;
  const [y, m, d] = s.split("-").map(Number);
  const t = new Date(Date.UTC(y, m - 1, d));
  if (t.getUTCFullYear() !== y || t.getUTCMonth() !== m - 1 || t.getUTCDate() !== d) return null;
  return t;
}

/** True for a real calendar date written YYYY-MM-DD. */
export function validDate(s) {
  return parts(s) !== null;
}

/**
 * The day a game page plays, from its query string (`?date=YYYY-MM-DD`) and
 * the server's today. Returns {date, archive} or {error} (a code in
 * ARCHIVE_MESSAGES). No date, or today's, is today's puzzle.
 */
export function pickDate(search, today) {
  const params = new URLSearchParams(search || "");
  if (!params.has("date")) return { date: today, archive: false };
  const date = params.get("date");
  if (params.getAll("date").length !== 1 || !validDate(date)) return { error: "invalid_date" };
  // ISO dates compare correctly as strings.
  if (date > today) return { error: "future" };
  return { date, archive: date !== today };
}

/** "Dec 11, 2026"; with weekday, "Fri, Dec 11, 2026". */
export function formatDate(date, { weekday = false } = {}) {
  const t = parts(date);
  if (!t) return "";
  const text = `${MONTHS[t.getUTCMonth()]} ${t.getUTCDate()}, ${t.getUTCFullYear()}`;
  return weekday ? `${DAYS[t.getUTCDay()]}, ${text}` : text;
}

/** The tag next to a game's title. */
export function tagText({ date, archive }) {
  return archive ? `Puzzle for ${formatDate(date)}` : "Today's puzzle";
}

/** A past day's result says which day it was, on its first line. */
export function datedShare(share, { date, archive }) {
  if (!archive) return share;
  const [first, ...rest] = String(share).split("\n");
  return [`${first} · ${formatDate(date)}`, ...rest].join("\n");
}

/** Link to play `slug` on `date` (today's page when date is null). */
export function playHref(slug, date = null) {
  const page = `/${encodeURIComponent(slug)}.html`;
  return date ? `${page}?date=${encodeURIComponent(date)}` : page;
}

/**
 * The archive page's sections from GET /api/archive: one per game with a
 * valid slug, each with links to its past days (newest first, as sent).
 * Anything malformed is dropped rather than shown.
 */
export function archiveSections(body) {
  const today = body && validDate(body.today) ? body.today : null;
  const list = body && Array.isArray(body.games) ? body.games : [];
  return list
    .filter((g) => g && typeof g.slug === "string" && SLUG_RE.test(g.slug) && typeof g.title === "string")
    .map((g) => ({
      slug: g.slug,
      title: g.title,
      days: (Array.isArray(g.dates) ? g.dates : [])
        .filter((d) => validDate(d) && (today === null || d < today))
        .map((d) => ({ date: d, label: formatDate(d, { weekday: true }), href: playHref(g.slug, d) })),
    }));
}

/** "2 past puzzles", "1 past puzzle", "No past puzzles yet". */
export function daysText(count) {
  if (count === 0) return "No past puzzles yet";
  return count === 1 ? "1 past puzzle" : `${count} past puzzles`;
}
