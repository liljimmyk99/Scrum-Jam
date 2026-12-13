// The parts of Team Clues that need no DOM.

export const COLOR_NAMES = { blue: "Blue", orange: "Orange", neutral: "Neutral" };

export function leftText(team) {
  return `${COLOR_NAMES[team.team]}: ${team.left} left`;
}

const current = (view) => view.teams.find((t) => t.team === view.team);

/** The line beside the clue: who the room is waiting on. */
export function progressText(view) {
  const team = COLOR_NAMES[view.team];
  if (view.phase === "over") {
    return view.winner ? `${COLOR_NAMES[view.winner]} wins. Here is the key.` : "It is a tie. Here is the key.";
  }
  if (view.phase === "clue") return `Waiting for ${current(view).clueGiver.name}'s clue.`;
  return `${team} is guessing. ${view.guesses} of ${view.clue.count} found.`;
}

/** What happened last, or "". */
export function lastText(last) {
  if (!last) return "";
  const team = COLOR_NAMES[last.team];
  const found = last.word ? `${team} guessed ${last.word}: ${COLOR_NAMES[last.color]}.` : "";
  switch (last.reason) {
    case "miss":
      return `${found} Turn over.`;
    case "used":
      return `${found} All guesses used.`;
    case "hit":
      return found;
    case "ended":
      return `${team} ended the turn.`;
    case "time":
      return `${team} ran out of time.`;
    default:
      return `${team} got no clue in time.`;
  }
}

/** Who the viewer is in this round. */
export function roleText(view) {
  if (view.role === "watcher") return "You are watching.";
  const team = `You are on ${COLOR_NAMES[view.yourTeam]}.`;
  switch (view.role) {
    case "cluegiver":
      return `${team} You give the clues and see the key.`;
    case "picker":
      return `${team} You pick the words.`;
    case "sidelined":
      return `${team} You have seen the key, so sit this out.`;
    default:
      return `${team} You suggest words.`;
  }
}

const myTurn = (view) => view.yourTeam === view.team;

/** What the viewer may do with a hidden word: "guess", "suggest" or null. */
export function tileAction(view) {
  if (view.phase !== "guess" || !myTurn(view)) return null;
  if (view.role === "picker") return "guess";
  return view.role === "suggester" ? "suggest" : null;
}

export function hintText(view) {
  if (view.phase === "over") return "";
  const action = tileAction(view);
  if (action === "guess") return "Tap a word to guess it for your team. A wrong color ends the turn.";
  if (action === "suggest") {
    const picker = current(view).picker.name;
    return `Tap a word to suggest it. ${picker} is picking for ${COLOR_NAMES[view.team]}.`;
  }
  if (view.phase === "clue" && myTurn(view) && view.role === "cluegiver") {
    return "Send one word that is not on the grid, and how many words it points to.";
  }
  return "";
}

/** Why a clue would be refused, or "". The server checks again. */
export function clueProblem(text, tiles) {
  const clue = text.trim();
  if (!clue) return "Type a clue first.";
  if (/\s/.test(clue)) return "A clue is one word, with no spaces.";
  if (tiles.some((t) => t.word.toLowerCase() === clue.toLowerCase())) return "That word is on the grid.";
  return "";
}

/** The small text under a word. */
export function tileLabel(tile) {
  if (tile.color) return COLOR_NAMES[tile.color];
  if (tile.key) return `Key: ${COLOR_NAMES[tile.key]}`;
  return "";
}

export function suggestLabel(tile) {
  const names = tile.suggestions ?? [];
  return names.length ? `Idea: ${names.join(", ")}` : "";
}

export function tileName(tile, action) {
  const parts = [action && !tile.color ? `${action === "guess" ? "Guess" : "Suggest"} ${tile.word}` : tile.word];
  if (tile.color) parts.push(`revealed ${COLOR_NAMES[tile.color]}`);
  if (tile.key) parts.push(`key ${COLOR_NAMES[tile.key]}`);
  if (tile.suggestions?.length) parts.push(`suggested by ${tile.suggestions.join(", ")}`);
  return parts.join(", ");
}

/** One line per team saying who does what. */
export function rosterText(team) {
  const others = team.members
    .filter((m) => m.id !== team.clueGiver.id && m.id !== team.picker.id)
    .map((m) => m.name);
  const roles = `${COLOR_NAMES[team.team]}: ${team.clueGiver.name} gives clues, ${team.picker.name} picks.`;
  return others.length ? `${roles} With ${others.join(", ")}.` : roles;
}
