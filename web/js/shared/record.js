// Sends a finished daily game's result to the team history and shows the
// streak in `line` (a <p> in the end panel). History may be off on the server
// (404) or unreachable: then the line stays hidden and nothing else changes.
import { cleanResult, endingStreakText } from "../history-logic.js";
import { postResult } from "./api.js";

export async function recordResult(slug, date, result, line) {
  line.hidden = true;
  const clean = cleanResult(result);
  if (!clean || !date) return;
  try {
    const text = endingStreakText(await postResult(slug, date, clean), slug);
    line.textContent = text;
    line.hidden = text === "";
  } catch {
    // history off or offline: the game itself is unaffected
  }
}
