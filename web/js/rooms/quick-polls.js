// Quick Polls: vote on a side, then see the split (internal/games/quickpolls).
import { button, el } from "../shared/widgets.js";
import { countdown, loadStyle, playerChip, setText } from "./common.js";
import { statusText, votesText } from "./quick-polls-logic.js";

export const messages = { too_late: "That poll has moved on." };

export function mount(container, { move, announce }) {
  loadStyle("quick-polls");
  const top = el("div", "room-status");
  const number = el("span");
  const clock = el("span", "text-mono");
  top.append(number, clock);
  const intro = el("p", "text-muted polls-kind", "This or that");
  const question = el("h3", "polls-question");

  const choices = el("div", "polls-choices");
  const results = el("div", "polls-results");
  const sides = [0, 1].map((side) => {
    const choose = button("", `btn polls-choice polls-side-${side}`);
    choose.addEventListener("click", () => move({ poll: current.poll, vote: side }));
    choices.appendChild(choose);

    const box = el("section", `card stack polls-side-${side}`);
    const head = el("div", "room-status");
    const label = el("h4");
    const count = el("span");
    head.append(label, count);
    const bar = el("progress", "polls-meter");
    bar.setAttribute("aria-hidden", "true");
    const voters = el("div", "row");
    box.append(head, bar, voters);
    results.appendChild(box);
    return { choose, label, count, bar, voters };
  });

  const status = el("p", "room-note text-muted");
  const next = button("Next", "btn btn-primary room-wide");
  next.addEventListener("click", (event) => event.detail > 1 || move({ poll: current.poll, next: true }));
  container.append(top, intro, question, choices, results, status, next);

  const clockdown = countdown(clock);
  let current = null;
  let told = "";

  return {
    update(view, state) {
      current = view;
      const playing = state.you.playing;
      setText(number, `Poll ${view.poll} of ${view.total}`);
      setText(question, view.question);
      clockdown.set(view.secondsLeft);
      choices.hidden = view.revealed || !playing;
      results.hidden = !view.revealed;
      next.hidden = !view.revealed || !playing;
      setText(next, view.poll === view.total ? "Finish" : "Next poll");
      sides.forEach((side, i) => {
        setText(side.choose, view.options[i]);
        side.choose.setAttribute("aria-pressed", String(view.yourVote === i));
        if (!view.revealed) return;
        const voters = view.results[i];
        setText(side.label, view.options[i]);
        setText(side.count, votesText(voters.length));
        side.bar.max = Math.max(1, view.results[0].length + view.results[1].length);
        side.bar.value = voters.length;
        side.voters.textContent = "";
        for (const v of voters) side.voters.appendChild(playerChip(state, v.id, v.name));
      });
      setText(status, statusText(view, playing));
      const news = view.revealed
        ? `${view.options[0]}: ${votesText(view.results[0].length)}. ${view.options[1]}: ${votesText(view.results[1].length)}.`
        : `Poll ${view.poll}: ${view.question}`;
      if (news !== told) announce(news);
      told = news;
    },
    destroy: () => clockdown.stop(),
  };
}
