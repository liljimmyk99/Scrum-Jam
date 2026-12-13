// Quick Trivia: four choices against the clock (internal/games/quicktrivia).
import { formatElapsed } from "../shared/format.js";
import { button, el } from "../shared/widgets.js";
import { loadStyle, nameOf, setText } from "./common.js";
import { LETTERS, optionTag, pointsOf, scoresTitle, statusText } from "./quick-trivia-logic.js";

export const messages = {
  too_late: "That question has closed.",
  already_answered: "Your answer is already locked in.",
};

export function mount(container, { move, announce }) {
  loadStyle("quick-trivia");
  const layout = el("div", "trivia");
  const main = el("div", "stack trivia-main");

  const top = el("div", "room-status");
  const number = el("span");
  const clock = el("span", "text-mono trivia-clock");
  top.append(number, clock);
  const bar = el("progress", "trivia-time");
  // Only a picture of the clock above, which is text.
  bar.setAttribute("aria-hidden", "true");
  const question = el("h3", "trivia-question");

  const choices = el("div", "trivia-choices");
  const options = LETTERS.map((letter, i) => {
    const choose = button("", "btn trivia-choice");
    const text = el("span", "trivia-text");
    const tag = el("span", "trivia-tag");
    const picks = el("span", "trivia-picks text-muted");
    choose.append(el("span", "text-mono text-muted", letter), text, tag, picks);
    // aria-disabled, not disabled, so focus stays on the button.
    choose.addEventListener("click", () => {
      if (choose.getAttribute("aria-disabled") !== "true") move({ question: current.number, answer: i });
    });
    choices.appendChild(choose);
    return { choose, text, tag, picks };
  });
  const status = el("p", "room-note text-muted");
  main.append(top, bar, question, choices, status);

  const aside = el("aside", "card stack trivia-scores");
  const title = el("h4");
  const list = el("ol", "trivia-list");
  aside.append(title, list);
  layout.append(main, aside);
  container.append(layout);

  let current = null;
  let told = "";
  let end = 0;
  let handle = null;
  const stop = () => {
    clearInterval(handle);
    handle = null;
  };
  const tick = () => {
    const left = Math.max(0, (end - Date.now()) / 1000);
    bar.value = left;
    setText(clock, `${formatElapsed(Math.ceil(left))} left`);
    if (left === 0) stop();
  };

  return {
    update(view, state) {
      current = view;
      const playing = state.you.playing;
      const points = playing ? ` · ${pointsOf(view, state.you.id)} pts` : "";
      setText(number, `Question ${view.number} of ${view.total}${points}`);
      setText(question, view.question);

      stop();
      bar.hidden = clock.hidden = view.revealed;
      if (!view.revealed) {
        bar.max = view.limit;
        end = Date.now() + view.secondsLeft * 1000;
        handle = setInterval(tick, 100);
        tick();
      }

      const locked = view.revealed || !playing || view.yourAnswer !== null;
      options.forEach((option, i) => {
        setText(option.text, view.options[i]);
        setText(option.tag, optionTag(view, i));
        setText(option.picks, view.revealed ? `${view.picks[i]} picked` : "");
        option.choose.setAttribute("aria-disabled", String(locked));
        option.choose.setAttribute("aria-pressed", String(view.yourAnswer === i));
        option.choose.classList.toggle("trivia-right", view.revealed && view.correct === i);
        option.choose.classList.toggle("trivia-wrong", view.revealed && view.yourAnswer === i && view.correct !== i);
      });
      setText(status, statusText(view, playing));

      setText(title, scoresTitle(view));
      list.textContent = "";
      view.standings.forEach((s, i) => {
        const name = nameOf(state, s.id, s.name);
        const row = el("li", "room-status");
        row.append(
          el("span", "room-player-name", `${i + 1}. ${s.id === state.you.id ? `${name} (you)` : name}`),
          el("span", "text-mono", String(s.points)),
        );
        list.appendChild(row);
      });

      const news = view.revealed
        ? `The answer is ${view.options[view.correct]}. ${statusText(view, playing)}`
        : `Question ${view.number}: ${view.question}`;
      if (news !== told) announce(news);
      told = news;
    },
    destroy: stop,
  };
}
