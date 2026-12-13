// Both game lists: daily games and room games. Each is an array of
// {slug, title, blurb}, or null if it could not be loaded.
import { request } from "./api.js";

async function list(url) {
  try {
    const { games } = await request(url);
    return Array.isArray(games) ? games : null;
  } catch {
    return null;
  }
}

export async function loadCatalog() {
  const [solo, room] = await Promise.all([list("/api/games"), list("/api/rooms/games")]);
  return { solo, room };
}
