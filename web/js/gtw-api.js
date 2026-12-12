// Guess the Word API calls (it has its own routes; see shared/api.js).
import { request } from "./shared/api.js";

export { ApiError, fetchToday } from "./shared/api.js";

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
