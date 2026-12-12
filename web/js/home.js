// Placeholder home page: one link per game. The landing page is M6.
import { request } from "./shared/api.js";

const list = document.getElementById("games");

try {
  const { games } = await request("/api/games");
  list.textContent = "";
  for (const game of games) {
    const link = document.createElement("a");
    link.className = "btn";
    link.href = `/${encodeURIComponent(game.slug)}.html`;
    link.textContent = game.title;
    list.appendChild(link);
  }
} catch {
  list.textContent = "Could not load the list of games. Reload to try again.";
}
