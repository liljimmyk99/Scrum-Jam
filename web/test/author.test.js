import test from "node:test";
import assert from "node:assert/strict";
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
  monthTitle,
  nextOpenDate,
  parseBrackets,
  puzzlePath,
  shiftMonth,
  tokenStore,
  tracePath,
  upcomingCount,
  validDate,
  wordList,
} from "../js/author-logic.js";

const TODAY = "2026-12-13";

test("validDate and puzzlePath accept only real dates and authored games", () => {
  assert.ok(validDate("2028-02-29"));
  for (const bad of ["2026-02-29", "2026-1-01", "", null, "2026-12-13/../x"]) assert.equal(validDate(bad), false);
  assert.equal(puzzlePath("mini-crossword", TODAY), "/api/author/puzzles/mini-crossword/2026-12-13");
  assert.throws(() => puzzlePath("guess-the-word", TODAY));
  assert.throws(() => puzzlePath("mini-crossword", "../../etc"));
  assert.throws(() => puzzlePath("../x", TODAY));
  assert.deepEqual(AUTHOR_GAMES, ["group-the-words", "crack-the-brackets", "find-the-theme", "mini-crossword"]);
});

test("monthGrid lays a month out in Sunday-first weeks", () => {
  const weeks = monthGrid({ year: 2026, month: 12 }, new Set(["2026-12-20", "2026-12-01"]), TODAY);
  assert.equal(weeks.length, 5);
  assert.ok(weeks.every((w) => w.length === 7));
  // 1 December 2026 is a Tuesday.
  assert.deepEqual(weeks[0].slice(0, 2), [null, null]);
  assert.deepEqual(weeks[0][2], { date: "2026-12-01", day: 1, queued: true, past: true, today: false });
  const cells = weeks.flat().filter(Boolean);
  assert.equal(cells.length, 31);
  assert.deepEqual(cells[12], { date: TODAY, day: 13, queued: false, past: false, today: true });
  assert.equal(cells[19].queued, true);
  // February 2026 starts on a Sunday and fills four weeks exactly.
  assert.equal(monthGrid({ year: 2026, month: 2 }, new Set(), TODAY).length, 4);
});

test("shiftMonth crosses years; monthTitle names the month", () => {
  assert.deepEqual(shiftMonth({ year: 2026, month: 12 }, 1), { year: 2027, month: 1 });
  assert.deepEqual(shiftMonth({ year: 2026, month: 1 }, -1), { year: 2025, month: 12 });
  assert.deepEqual(shiftMonth({ year: 2026, month: 5 }, -17), { year: 2024, month: 12 });
  assert.equal(monthTitle({ year: 2026, month: 12 }), "December 2026");
});

test("nextOpenDate and upcomingCount look from today on", () => {
  const q = new Set(["2026-12-13", "2026-12-14", "2026-12-16"]);
  assert.equal(nextOpenDate(q, TODAY), "2026-12-15");
  assert.equal(nextOpenDate(new Set(["2026-12-31"]), "2026-12-31"), "2027-01-01");
  assert.equal(nextOpenDate(q, TODAY, 2), null);
  assert.equal(upcomingCount(["2026-12-01", "2026-12-13", "2027-01-01"], TODAY), 2);
});

test("the token is kept in session storage only, and survives a broken one", () => {
  const data = new Map();
  const storage = {
    getItem: (k) => data.get(k) ?? null,
    setItem: (k, v) => data.set(k, v),
    removeItem: (k) => data.delete(k),
  };
  const store = tokenStore(storage);
  assert.equal(store.get(), null);
  store.set("t".repeat(30));
  assert.equal(tokenStore(storage).get(), "t".repeat(30));
  store.clear();
  assert.equal(store.get(), null);
  const broken = { getItem() { throw new Error("x"); }, setItem() { throw new Error("x"); }, removeItem() { throw new Error("x"); } };
  const mem = tokenStore(broken);
  mem.set("m".repeat(30));
  assert.equal(mem.get(), "m".repeat(30));
  mem.clear();
  assert.equal(mem.get(), null);
  assert.equal(tokenStore(null).get(), null);
});

test("cleanToken and authHeaders", () => {
  assert.equal(cleanToken("  " + "a".repeat(24) + " "), "a".repeat(24));
  for (const bad of ["short", "a".repeat(23), "a".repeat(20) + " bcd", "é".repeat(30), "a".repeat(257), null]) {
    assert.equal(cleanToken(bad), null, String(bad));
  }
  assert.deepEqual(authHeaders("tok"), { Authorization: "Bearer tok" });
  assert.deepEqual(authHeaders("tok", true), { Authorization: "Bearer tok", "Content-Type": "application/json" });
  assert.match(authorMessage("exists"), /Replace/);
  assert.match(authorMessage("weird"), /went wrong/);
});

test("wordList splits on spaces and commas and upper-cases", () => {
  assert.deepEqual(wordList(" push, pull  merge,fetch "), ["PUSH", "PULL", "MERGE", "FETCH"]);
  assert.deepEqual(wordList(""), []);
});

const GROUPS = [
  { name: "Git commands", words: "push pull merge fetch" },
  { name: "Board games", words: "chess, risk, clue, sorry" },
  { name: "Agile words", words: "SPRINT STANDUP RETRO DEMO" },
  { name: "___ board", words: "key surf skate card" },
];

test("Group the Words: a good puzzle and the usual mistakes", () => {
  const { puzzle, errors } = buildGroupTheWords(GROUPS);
  assert.deepEqual(errors, []);
  assert.deepEqual(puzzle.groups[0], { name: "Git commands", words: ["PUSH", "PULL", "MERGE", "FETCH"] });
  const bad = buildGroupTheWords([
    { name: " ", words: "push pull merge" },
    { name: "x".repeat(61), words: "a b c d" },
    { name: "Dup", words: "PUSH ONE TWO THREE" },
    { name: "Ok", words: "ab12 cd ef gh" },
  ]);
  assert.equal(bad.puzzle, null);
  const text = bad.errors.join("\n");
  for (const want of [/Group 1 needs a name/, /Group 1 needs exactly four/, /over 60/, /"A" must be 2-12/, /"PUSH" is used twice/, /"AB12"/]) {
    assert.match(text, want);
  }
  assert.equal(buildGroupTheWords(GROUPS.slice(0, 3)).puzzle, null);
});

test("Crack the Brackets mirrors the server's parser", () => {
  const good = "The [meeting held on your [body parts in shoes=FEET]=STANDUP|STAND-UP] ran long.";
  assert.deepEqual(parseBrackets(good).errors, []);
  assert.deepEqual(parseBrackets(good).clues.map((c) => c.answers[0]), ["FEET", "STANDUP"]);
  assert.deepEqual(buildCrackTheBrackets(good).puzzle, { text: good });
  const cases = [
    ["", /Write the sentence/],
    ["No clues at all.", /0 clues/],
    ["[a=ONE] and [b=TWO]", /inside another/],
    ["[a [b=TWO]=ONE", /closing/],
    ["a ] b [c [d=X]=Y]", /comes before/],
    ["a = b [c [d=X]=Y]", /outside any clue/],
    ["[[x=A]=B] [[y=a]=C]", /"a" must be capitals/],
    ["[[x=SAME]=B] [[y=SAME]=C]", /answers two clues/],
    ["[[=A]=B]", /no text/],
    ["[a [b [c [d [e=E]=D]=C]=B]=A]", /four deep/],
    ["[[x=A]=B]" + "y".repeat(600), /most is 600/],
  ];
  for (const [text, want] of cases) {
    const { errors } = parseBrackets(text);
    assert.match(errors.join("\n"), want, text);
    assert.equal(buildCrackTheBrackets(text).puzzle, null);
  }
});

const GRID = ["RELGHA", "AHADTN", "SAMMUE", "HGGSVI", "COECDO", "ETAHEN"];

test("Find the Theme traces words through touching cells", () => {
  assert.ok(tracePath(GRID, "MUTE"));
  assert.ok(tracePath(GRID, "VIDEO"));
  assert.equal(tracePath(GRID, "ZEBRA"), null);
  // A cell is not used twice.
  assert.equal(tracePath(["ABCDEF", "GHIJKL", "MNOPQR", "STUVWX", "YZABCD", "EFGHIJ"], "ABA"), null);
  const { puzzle, errors } = buildFindTheTheme({ theme: " On the call ", rows: GRID.map((r) => r.toLowerCase()), words: "mute echo chat lag share video" });
  assert.deepEqual(errors, []);
  assert.deepEqual(puzzle, { theme: "On the call", grid: GRID, words: ["MUTE", "ECHO", "CHAT", "LAG", "SHARE", "VIDEO"] });
  const bad = buildFindTheTheme({ theme: "", rows: ["ABC", ...GRID.slice(1)], words: "mute mute zz" });
  const text = bad.errors.join("\n");
  assert.equal(bad.puzzle, null);
  for (const want of [/Give the theme/, /Row 1 must be exactly six/, /"MUTE" is listed twice/, /"ZZ" must be 3-12/]) assert.match(text, want);
  assert.match(buildFindTheTheme({ theme: "t", rows: GRID, words: "mute echo zebra" }).errors.join(), /"ZEBRA" cannot be traced/);
  assert.match(buildFindTheTheme({ theme: "t", rows: GRID, words: "mute echo" }).errors.join(), /2 words/);
});

const ROWS = ["#OPTS", "FLARE", "LINEN", "EVENT", "WELD#"];
const CLUES = {
  across: { 1: "Makes a choice", 5: "Sudden burst of flame", 6: "Fabric woven from flax", 7: "On the calendar", 8: "Join metal using heat" },
  down: { 1: "Small fruit", 2: "Group of speakers", 3: "Direction numbers are heading", 4: "Already left your outbox", 5: "Traveled by plane" },
};

test("Mini Crossword numbers the grid like the server", () => {
  const { across, down, errors } = crosswordEntries(ROWS);
  assert.deepEqual(errors, []);
  assert.deepEqual(across.map((e) => `${e.num}${e.word}`), ["1OPTS", "5FLARE", "6LINEN", "7EVENT", "8WELD"]);
  assert.deepEqual(down.map((e) => `${e.num}${e.word}`), ["1OLIVE", "2PANEL", "3TREND", "4SENT", "5FLEW"]);
  assert.match(crosswordEntries(["#####", "#A###", "#####", "#####", "#####"]).errors.join(), /touches no other/);
  assert.match(crosswordEntries(["ABC", "ABCDE"]).errors.join(), /Row 1 must be five/);
});

test("Mini Crossword needs every clue and no give-aways", () => {
  const { puzzle, errors } = buildMiniCrossword(ROWS.map((r) => r.toLowerCase()), { ...CLUES, across: { ...CLUES.across, 9: "stray" } });
  assert.deepEqual(errors, []);
  assert.deepEqual(puzzle.rows, ROWS);
  assert.deepEqual(Object.keys(puzzle.across), ["1", "5", "6", "7", "8"]);
  const bad = buildMiniCrossword(ROWS, { across: { ...CLUES.across, 1: " ", 5: "A big flare" }, down: CLUES.down });
  assert.match(bad.errors.join("\n"), /1 Across \(OPTS\) needs a clue/);
  assert.match(bad.errors.join("\n"), /gives away FLARE/);
  assert.equal(bad.puzzle, null);
});

test("formValues fills each form from a saved puzzle", () => {
  assert.deepEqual(formValues("group-the-words", { groups: [{ name: "A", words: ["X", "Y"] }] })[0], { name: "A", words: "X Y" });
  assert.equal(formValues("group-the-words", null).length, 4);
  assert.deepEqual(formValues("crack-the-brackets", { text: "t" }), { text: "t" });
  assert.deepEqual(formValues("find-the-theme", { theme: "T", grid: GRID, words: ["MUTE"] }), { theme: "T", rows: GRID, words: "MUTE" });
  assert.deepEqual(formValues("mini-crossword", {}).rows, ["", "", "", "", ""]);
  assert.equal(formValues("nope", {}), null);
  // A round trip through the form gives the same puzzle back.
  const v = formValues("mini-crossword", { rows: ROWS, ...CLUES });
  assert.deepEqual(buildMiniCrossword(v.rows, v).puzzle.down, Object.fromEntries(Object.entries(CLUES.down)));
});
