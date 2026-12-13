// The parts of One Clue Each that need no DOM.

/** The header line. A "round" on screen is one turn of the game. */
export function scoreText(view) {
  return `Round ${view.turn} of ${view.total} · ${view.points} ${view.points === 1 ? "point" : "points"} so far`;
}

/** "guesser", "giver" or "watcher". */
export function roleOf(view, state) {
  if (!state.you.playing) return "watcher";
  return state.you.id === view.guesser.id ? "guesser" : "giver";
}

export function headline(view, role, name) {
  if (role === "guesser") return "You are guessing";
  return `${name} is guessing`;
}

export function cluesInText(view) {
  return `${view.cluesIn} of ${view.clueGivers} clues in`;
}

export function surviveText(clues) {
  const left = clues.filter((c) => !c.removed).length;
  return `${left} of ${clues.length} survive`;
}

/** The badge on a removed clue. */
export function removedText(why) {
  if (why === "matched") return "Matched, removed";
  if (why === "secret") return "Same as the word, removed";
  return "Removed";
}

/** What everyone but the guesser reads while the guess is made. */
export function waitingForGuess(clues, name) {
  const left = (clues || []).filter((c) => !c.removed).map((c) => `"${c.text}"`);
  if (left.length === 0) return `No clue survived. ${name} can still guess, or pass.`;
  const list = left.length === 1 ? left[0] : `${left.slice(0, -1).join(", ")} and ${left.at(-1)}`;
  return `${name} sees ${list} and gets one guess.`;
}

/** The result of a turn, for the reveal. */
export function resultText(view, role, name) {
  const who = role === "guesser" ? "You" : name;
  switch (view.result) {
    case "correct":
      return `Correct! ${who} guessed ${view.word}.`;
    case "wrong":
      return `Not this time. ${who} guessed "${view.guess}". The word was ${view.word}.`;
    case "passed":
      return `${who} passed. The word was ${view.word}.`;
    case "timeout":
      return `Time ran out. The word was ${view.word}.`;
    default:
      return `${who} ${role === "guesser" ? "were" : "was"} away, so the turn was skipped. The word was ${view.word}.`;
  }
}

/** The line under the clue box. */
export function sentText(yourClue) {
  return yourClue ? `Clue sent: "${yourClue}". You can change it until the time is up or everyone is in.` : "";
}
