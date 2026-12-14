// Pure logic for Team vote (internal/games/vote). No DOM, no network. What
// Race shares is in daily-logic.js.
import { actionText, guessesText } from "./daily-logic.js";

/** The host's starting choices from the game info's setup. */
export function defaultOptions(setup) {
  return { game: setup.games[0]?.slug ?? "", date: "", seconds: setup.defaultSeconds };
}

export const secondsLabel = (n) => `${n} seconds a turn`;

const votesText = (n) => `${n} ${n === 1 ? "vote" : "votes"}`;

/** "Votes in: 2 of 4" over the players of the round. */
export function votedLine(view, playerCount) {
  return view.over ? "Voting is closed." : `Votes in: ${view.voted.length} of ${playerCount}`;
}

/** The open turn's tally as rows to show: [{text, count, label}]. */
export function tallyRows(view) {
  return view.tally.map((o) => ({
    text: actionText(view.game, o.action),
    count: o.count,
    label: votesText(o.count),
  }));
}

/**
 * What happened in a closed turn, in one or two sentences. `nameOf(id)` is a
 * player's name.
 */
export function lastTurnText(last, game, nameOf) {
  if (!last) return "";
  if (!last.played) return `Turn ${last.turn}: nobody voted, so no guess was played.`;
  const total = last.options.reduce((n, o) => n + o.count, 0);
  const winner = last.options[0];
  const text = `Turn ${last.turn}: ${actionText(game, last.played)} was played with ${winner.count} of ${votesText(total)}.`;
  return last.tie ? `${text} It was a tie; ${nameOf(last.by)} suggested it first.` : text;
}

/** Each guess of a closed turn with who voted for it: [{text, count, label, voters}]. */
export function lastTurnRows(last, game, nameOf) {
  if (!last) return [];
  return last.options.map((o) => ({
    text: actionText(game, o.action),
    count: o.count,
    label: votesText(o.count),
    voters: (o.voters ?? []).map(nameOf).join(", "),
  }));
}

/** The line under the board for a player, or a watcher (view.you is unset). */
export function statusLine(view) {
  const moves = view.team.actions.length;
  if (view.over) {
    if (view.team.status === "solved") return `The team solved it in ${guessesText(moves)}.`;
    if (view.stalled) return "Nobody voted for three turns, so the game ended.";
    return "Out of tries.";
  }
  if (!view.you) return "You are watching. The team is voting.";
  if (view.you.vote === null || view.you.vote === undefined) return "Send your guess for this turn.";
  return `Your vote: ${actionText(view.game, view.you.vote)}. You can change it until the turn closes.`;
}

/** What to announce since `prev`: a closed turn, then the end. */
export function turnNews(prev, next, nameOf) {
  if (!prev) return [];
  const news = [];
  if (next.last && next.last.turn !== prev.last?.turn) news.push(lastTurnText(next.last, next.game, nameOf));
  if (next.over && !prev.over) {
    news.push(statusLine(next));
    if (next.answer) news.push(`The answer is ${next.answer.join("; ")}.`);
  }
  return news;
}
