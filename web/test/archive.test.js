import test from "node:test";
import assert from "node:assert/strict";
import {
  archiveSections,
  datedShare,
  daysText,
  formatDate,
  pickDate,
  playHref,
  tagText,
  validDate,
} from "../js/archive-logic.js";
import { loadState, saveState, storageKey } from "../js/shared/storage.js";
import { storageKey as gtwKey } from "../js/gtw-storage.js";

const TODAY = "2026-12-13";

test("validDate takes only real calendar dates", () => {
  assert.ok(validDate("2026-12-11"));
  assert.ok(validDate("2028-02-29"));
  for (const bad of ["2026-02-29", "2026-13-01", "2026-1-01", " 2026-12-11", "2026-12-11x", "", null, 20261211]) {
    assert.equal(validDate(bad), false, String(bad));
  }
});

test("pickDate: no date or today's is today's puzzle", () => {
  assert.deepEqual(pickDate("", TODAY), { date: TODAY, archive: false });
  assert.deepEqual(pickDate("?other=1", TODAY), { date: TODAY, archive: false });
  assert.deepEqual(pickDate(`?date=${TODAY}`, TODAY), { date: TODAY, archive: false });
});

test("pickDate: a past day is an archive puzzle", () => {
  assert.deepEqual(pickDate("?date=2026-12-11", TODAY), { date: "2026-12-11", archive: true });
});

test("pickDate: future days and bad dates are refused", () => {
  assert.deepEqual(pickDate("?date=2026-12-14", TODAY), { error: "future" });
  assert.deepEqual(pickDate("?date=2027-01-01", TODAY), { error: "future" });
  for (const bad of [
    "?date=",
    "?date=tomorrow",
    "?date=2026-02-30",
    "?date=../x",
    "?date=2026-12-11&date=2026-12-12",
  ]) {
    assert.deepEqual(pickDate(bad, TODAY), { error: "invalid_date" }, bad);
  }
});

test("formatDate and the title tag", () => {
  assert.equal(formatDate("2026-12-11"), "Dec 11, 2026");
  assert.equal(formatDate("2026-12-11", { weekday: true }), "Fri, Dec 11, 2026");
  assert.equal(formatDate("nope"), "");
  assert.equal(tagText({ date: TODAY, archive: false }), "Today's puzzle");
  assert.equal(tagText({ date: "2026-12-11", archive: true }), "Puzzle for Dec 11, 2026");
});

test("datedShare marks only past days, on the first line", () => {
  const share = "Scrum Jam · Word Hunt · 5 words\nline";
  assert.equal(datedShare(share, { date: TODAY, archive: false }), share);
  assert.equal(
    datedShare(share, { date: "2026-12-11", archive: true }),
    "Scrum Jam · Word Hunt · 5 words · Dec 11, 2026\nline",
  );
});

test("playHref", () => {
  assert.equal(playHref("word-hunt"), "/word-hunt.html");
  assert.equal(playHref("word-hunt", "2026-12-11"), "/word-hunt.html?date=2026-12-11");
});

test("archiveSections keeps valid games and past days only", () => {
  const body = {
    today: TODAY,
    games: [
      {
        slug: "guess-the-word",
        title: "Guess the Word",
        dates: ["2026-12-12", "2026-12-11", TODAY, "2027-01-01", "x"],
      },
      { slug: "group-the-words", title: "Group the Words", dates: [] },
      { slug: "../evil", title: "Evil", dates: ["2026-12-11"] },
      { slug: "no-dates", title: "No dates" },
      null,
    ],
  };
  assert.deepEqual(archiveSections(body), [
    {
      slug: "guess-the-word",
      title: "Guess the Word",
      days: [
        { date: "2026-12-12", label: "Sat, Dec 12, 2026", href: "/guess-the-word.html?date=2026-12-12" },
        { date: "2026-12-11", label: "Fri, Dec 11, 2026", href: "/guess-the-word.html?date=2026-12-11" },
      ],
    },
    { slug: "group-the-words", title: "Group the Words", days: [] },
    { slug: "no-dates", title: "No dates", days: [] },
  ]);
  assert.deepEqual(archiveSections(null), []);
  assert.deepEqual(archiveSections({ games: "x" }), []);
});

test("daysText", () => {
  assert.equal(daysText(0), "No past puzzles yet");
  assert.equal(daysText(1), "1 past puzzle");
  assert.equal(daysText(2), "2 past puzzles");
});

test("progress is stored per day, so a past puzzle never touches today's", () => {
  assert.notEqual(storageKey("word-hunt", "2026-12-11"), storageKey("word-hunt", TODAY));
  assert.notEqual(gtwKey("2026-12-11"), gtwKey(TODAY));
});

test("saving a past day's game leaves today's saved game alone", () => {
  const data = new Map();
  const fake = { getItem: (k) => (data.has(k) ? data.get(k) : null), setItem: (k, v) => data.set(k, v) };
  const keep = (d) => d;
  assert.ok(saveState(fake, "word-hunt", TODAY, { found: ["TODAY"] }));
  assert.ok(saveState(fake, "word-hunt", "2026-12-11", { found: ["PAST"] }));
  assert.deepEqual(loadState(fake, "word-hunt", TODAY, keep), { found: ["TODAY"] });
  assert.deepEqual(loadState(fake, "word-hunt", "2026-12-11", keep), { found: ["PAST"] });
});
