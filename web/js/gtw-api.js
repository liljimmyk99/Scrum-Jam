// Thin client for the Guess the Word API. Throws ApiError with the server's code.

export class ApiError extends Error {
  constructor(code) {
    super(code);
    this.code = code;
  }
}

async function request(url, init) {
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

export function fetchInfo(date) {
  return request(`/api/guess-the-word/${encodeURIComponent(date)}`);
}

export function postGuess(date, guess, attempt) {
  return request(`/api/guess-the-word/${encodeURIComponent(date)}/guess`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ guess, attempt }),
  });
}
