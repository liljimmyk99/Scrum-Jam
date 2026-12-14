// Thin client for the game APIs. Throws ApiError with the server's code.

export class ApiError extends Error {
  constructor(code) {
    super(code);
    this.code = code;
  }
}

export async function request(url, init) {
  let res;
  try {
    res = await fetch(url, init);
  } catch {
    throw new ApiError("network");
  }
  let body = null;
  try {
    body = await res.json();
  } catch {
    // fall through with null
  }
  if (!res.ok) throw new ApiError((body && body.error) || "unknown");
  return body;
}

export async function fetchToday() {
  const body = await request("/api/today");
  return body.date;
}

/** The spoiler-free puzzle data for a game and date. */
export async function fetchPuzzle(game, date) {
  const body = await request(`/api/${game}/${encodeURIComponent(date)}`);
  return body.puzzle;
}

/** POST a move; the body and reply shapes are the game's own. */
export function postMove(game, date, move) {
  return request(`/api/${game}/${encodeURIComponent(date)}/move`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(move),
  });
}

/** Record how a daily game ended ({solved, score}); the reply has the streaks. */
export function postResult(game, date, result) {
  return request(`/api/${game}/${encodeURIComponent(date)}/result`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(result),
  });
}

/** Team history: {enabled, today?, streaks?, results?}. */
export function fetchHistory() {
  return request("/api/history");
}
