// Pure text helpers shared by the games. No DOM.

/** m:ss for a number of seconds. */
export function formatElapsed(totalSeconds) {
  const s = Math.max(0, Math.floor(totalSeconds));
  return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, "0")}`;
}

/**
 * The text "Copy result" copies: "Scrum Jam · <title> · <summary>" and then
 * the lines. Never put answers or letters from the puzzle in it.
 */
export function shareText(title, summary, lines = []) {
  return [`Scrum Jam · ${title} · ${summary}`, ...lines].join("\n");
}

const MESSAGES = {
  network: "Could not reach the server. Try again.",
  not_found: "There is no puzzle for today yet.",
  rate_limited: "Too many tries. Wait a moment and try again.",
};

/** A player message for an API error code; `extra` adds a game's own codes. */
export function errorMessage(code, extra = {}) {
  return extra[code] || MESSAGES[code] || "Something went wrong. Try again.";
}
