import test from "node:test";
import assert from "node:assert/strict";
import {
  CLOSING_WAIT_MS,
  createSaver,
  keptCount,
  MAX_WAIT_MS,
  PAUSE_MS,
  progressText,
  RESEND_MS,
  statusLabel,
} from "../js/rooms/categories-logic.js";

/** A saver on a clock that only moves when told. */
function harness() {
  let t = 1000;
  let pending = null;
  const sent = [];
  const out = { sent, ok: true };
  out.saver = createSaver({
    now: () => t,
    timers: {
      setTimeout: (run, ms) => (pending = { run, at: t + ms }),
      clearTimeout: (handle) => {
        if (handle === pending) pending = null;
      },
    },
    send: (answers, done) => {
      sent.push({ at: t, answers, done });
      return out.ok;
    },
  });
  out.wait = (ms) => {
    const end = t + ms;
    while (pending && pending.at <= end) {
      const { run, at } = pending;
      pending = null;
      t = at;
      run();
    }
    t = end;
  };
  return out;
}

test("typing is saved after a pause", () => {
  const h = harness();
  h.saver.deadline(90);
  h.saver.edit(["S"], false);
  h.wait(PAUSE_MS - 1);
  h.saver.edit(["Sw"], false);
  h.wait(PAUSE_MS - 1);
  assert.equal(h.sent.length, 0);
  h.wait(1);
  assert.deepEqual(h.sent.map((s) => s.answers), [["Sw"]]);
  h.saver.flush();
  assert.equal(h.sent.length, 1, "nothing new to send");
});

test("unbroken typing is saved too, but not at every key", () => {
  const h = harness();
  h.saver.deadline(90);
  for (let i = 0; i < 100; i++) {
    h.saver.edit(["x".repeat(i + 1)], false);
    h.wait(200);
  }
  assert.ok(h.sent.length >= 20000 / (MAX_WAIT_MS + 200) - 1 && h.sent.length <= 9, `${h.sent.length} saves`);
});

test("near the end, saves go out quickly even while typing", () => {
  const h = harness();
  h.saver.deadline(3);
  h.saver.edit(["S"], false);
  h.wait(200);
  h.saver.edit(["Sw"], false);
  h.wait(CLOSING_WAIT_MS - 200);
  assert.deepEqual(h.sent.map((s) => s.answers), [["Sw"]]);
});

test("a save that failed or was lost is sent again", () => {
  const h = harness();
  h.saver.deadline(90);
  h.ok = false;
  h.saver.edit(["Sofa"], true);
  h.saver.flush();
  h.saver.sync([""], false);
  h.wait(PAUSE_MS);
  assert.equal(h.sent.length, 1, "not straight away");
  h.ok = true;
  h.wait(RESEND_MS);
  h.saver.sync([""], false);
  h.wait(PAUSE_MS);
  assert.equal(h.sent.length, 2);
  h.wait(RESEND_MS);
  h.saver.sync(["Sofa"], true);
  h.wait(PAUSE_MS);
  assert.equal(h.sent.length, 2, "the server has it");
});

test("the server's view of nothing typed sends nothing", () => {
  const h = harness();
  h.saver.sync(["", ""], false);
  h.wait(10000);
  assert.equal(h.sent.length, 0);
});

test("counts and statuses are told in words", () => {
  assert.equal(progressText(["a", " ", ""], 1), "1 of 3 filled. 1 player is done.");
  assert.equal(statusLabel({ status: "match" }, "judge"), "Cancelled: same answer");
  assert.equal(statusLabel({ status: "letter" }, "judge"), "Cancelled: wrong letter");
  assert.equal(statusLabel({ status: "ok", challenges: 0, needed: 2 }, "judge"), "");
  assert.match(statusLabel({ status: "ok", challenges: 1, needed: 2 }, "judge"), /^1 of 2/);
  assert.match(statusLabel({ status: "ok" }, "result"), /10 points/);
  const answers = [[{ player: "p1", status: "ok" }], [{ player: "p1", status: "match" }, { player: "p2", status: "ok" }]];
  assert.equal(keptCount(answers, "p1"), 1);
});
