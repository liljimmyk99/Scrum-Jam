// The parts of Categories that need no DOM.

// A save waits for a pause in typing, but never too long, so that the server's
// message limit (see internal/rooms/doc.go) is kept and little is unsaved.
export const PAUSE_MS = 700;
export const MAX_WAIT_MS = 2500;
// Near the end of writing, save almost at once. The page's countdown can run a
// second or two behind the server's, hence the margin.
export const CLOSING_MS = 4000;
export const CLOSING_WAIT_MS = 300;
export const RESEND_MS = 3000;

/** An answer as the server will keep it, near enough to compare. */
export function tidy(text) {
  return text.replace(/\s+/g, " ").trim();
}

function same(values, done, other, otherDone) {
  return done === otherDone && values.every((v, i) => tidy(v) === tidy(other[i] ?? ""));
}

/**
 * Sends the answers as they are typed. `send(answers, done)` returns false if
 * it could not.
 */
export function createSaver({ send, now = Date.now, timers = globalThis }) {
  let values = [];
  let done = false;
  let unsent = false;
  let since = 0; // of the oldest unsent change
  let sentAt = -Infinity;
  let due = 0;
  let end = Infinity; // of writing
  let timer = null;

  const cancel = () => {
    timers.clearTimeout(timer);
    timer = null;
  };
  const flush = () => {
    cancel();
    if (!unsent) return;
    sentAt = now();
    unsent = send([...values], done) === false;
  };
  const schedule = () => {
    const t = now();
    let at = Math.min(t + PAUSE_MS, since + MAX_WAIT_MS);
    if (end - t <= CLOSING_MS) {
      // Typing on must not keep putting this off.
      at = Math.min(timer === null ? Infinity : due, t + CLOSING_WAIT_MS);
    }
    cancel();
    due = at;
    timer = timers.setTimeout(flush, Math.max(0, at - t));
  };

  return {
    deadline(secondsLeft) {
      end = now() + secondsLeft * 1000;
    },
    edit(next, nextDone) {
      values = [...next];
      done = nextDone;
      if (!unsent) since = now();
      unsent = true;
      schedule();
    },
    flush,
    /** What the server holds. A save that got lost is sent again. */
    sync(stored, storedDone) {
      if (timer !== null || now() - sentAt < RESEND_MS) return;
      if (!values.length || same(values, done, stored, storedDone)) return;
      since = now();
      unsent = true;
      schedule();
    },
    stop: cancel,
  };
}

export function progressText(answers, ready) {
  const filled = answers.filter((a) => tidy(a) !== "").length;
  const others = ready === 1 ? "1 player is done" : `${ready} players are done`;
  return `${filled} of ${answers.length} filled. ${others}.`;
}

/** What became of an answer, in words. */
export function statusLabel(answer, phase) {
  switch (answer.status) {
    case "match":
      return "Cancelled: same answer";
    case "letter":
      return "Cancelled: wrong letter";
    case "challenged":
      return "Removed by challenge";
    default:
      if (phase === "result") return "Survived, 10 points";
      if (!answer.challenges) return "";
      return `${answer.challenges} of ${answer.needed} challenges needed to remove it`;
  }
}

export function confirmedText(view) {
  return `${view.ready} of ${view.players} have finished judging.`;
}

/** How many of a player's answers survived. */
export function keptCount(answers, id) {
  return answers.flat().filter((a) => a.player === id && a.status === "ok").length;
}
