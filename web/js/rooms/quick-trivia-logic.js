// The parts of Quick Trivia that need no DOM.

export const LETTERS = ["A", "B", "C", "D"];

export function pointsOf(view, id) {
  return view.standings.find((s) => s.id === id)?.points ?? 0;
}

/** The heading over the scores, which only move at a reveal. */
export function scoresTitle(view) {
  const done = view.revealed ? view.number : view.number - 1;
  if (done === 0) return "Scores";
  return `Scores after ${done} ${done === 1 ? "question" : "questions"}`;
}

/** The mark beside an option, in words so it does not rest on color. */
export function optionTag(view, i) {
  const mine = view.yourAnswer === i;
  if (!view.revealed) return mine ? "Locked in" : "";
  if (view.correct === i) return mine ? "Correct, your answer" : "Correct answer";
  return mine ? "Your answer, wrong" : "";
}

/** The line under the options. */
export function statusText(view, playing) {
  if (view.revealed) {
    const last = view.number === view.total;
    const next = last ? "Final scores coming up." : "Next question coming up.";
    if (!playing) return next;
    let result = `Correct, +${view.gained} points.`;
    if (view.yourAnswer === null) result = "Time ran out.";
    else if (!view.gained) result = "Not this time.";
    return `${result} ${next}`;
  }
  const count = `${view.answered} of ${view.players} players have answered.`;
  if (playing && view.yourAnswer !== null) return `Answer locked. ${count}`;
  return `${count} The answer shows when everyone is in or time runs out.`;
}
