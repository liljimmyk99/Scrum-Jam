// Save and restore progress per game and date. No DOM. Takes the storage
// object as an argument so tests can pass fakes; every access is wrapped so
// private mode, quota errors or a missing storage never break a game.

const VERSION = 1;
const DATE_RE = /^\d{4}-\d{2}-\d{2}$/;

export function storageKey(game, date) {
  return `scrumjam:${game}:${date}`;
}

/** localStorage if it is usable, else null (it can throw on access). */
export function getStorage() {
  try {
    return window.localStorage || null;
  } catch {
    return null;
  }
}

/**
 * The saved state, or null (nothing saved, corrupt, or storage unusable).
 * `validate(data)` returns a clean copy of plausible data, or null.
 */
export function loadState(storage, game, date, validate) {
  if (!storage || !DATE_RE.test(String(date))) return null;
  try {
    const raw = storage.getItem(storageKey(game, date));
    if (raw === null || raw === undefined) return null;
    const saved = JSON.parse(raw);
    if (!saved || saved.v !== VERSION || saved.date !== date) return null;
    return validate(saved.data) || null;
  } catch {
    return null;
  }
}

/** Returns true on success, false if it could not be stored. */
export function saveState(storage, game, date, data) {
  if (!storage || !DATE_RE.test(String(date))) return false;
  try {
    storage.setItem(storageKey(game, date), JSON.stringify({ v: VERSION, date, data }));
    return true;
  } catch {
    return false;
  }
}
