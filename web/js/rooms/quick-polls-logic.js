// The parts of Quick Polls that need no DOM.

export function votesText(n) {
  return `${n} ${n === 1 ? "vote" : "votes"}`;
}

/** The line under the question. */
export function statusText(view, playing) {
  if (view.revealed) return "Here is how it split.";
  const count = `${view.votesIn} of ${view.voters} in.`;
  if (!playing) return `Votes stay hidden until everyone is in. ${count}`;
  if (view.yourVote === null) return `Votes stay hidden until everyone is in. ${count}`;
  return `Vote in. You can change it until everyone has voted. ${count}`;
}
