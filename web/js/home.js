// Placeholder home page: one link per game. The landing page is M6.
import { request } from "./shared/api.js";

const list = document.getElementById("games");

function link(href, title) {
  const a = document.createElement("a");
  a.className = "btn";
  a.href = href;
  a.textContent = title;
  return a;
}

async function showDaily() {
  try {
    const { games } = await request("/api/games");
    list.textContent = "";
    for (const game of games) list.appendChild(link(`/${encodeURIComponent(game.slug)}.html`, game.title));
  } catch {
    list.textContent = "Could not load the list of games. Reload to try again.";
  }
}

// Stays hidden when there are no room games, or the list cannot be loaded.
async function showRooms() {
  try {
    const { games } = await request("/api/rooms/games");
    const nav = document.getElementById("room-games");
    for (const game of games) nav.appendChild(link(`/room.html?game=${encodeURIComponent(game.slug)}`, game.title));
    document.getElementById("rooms").hidden = games.length === 0;
  } catch {
    // the daily games above still work
  }
}

showDaily();
showRooms();
