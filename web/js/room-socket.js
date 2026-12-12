// The connection to a seat, and reconnecting it. The seat token is the first
// message, never part of the URL. No DOM.
import { reconnectDelay, retryPlan } from "./room-logic.js";

// The server answers auth and every message (see internal/rooms/doc.go), and a
// page cannot see its pings, so silence this long means a dead connection.
export const AUTH_TIMEOUT_MS = 10000;
export const REPLY_TIMEOUT_MS = 8000;
// Hidden this long, a phone has likely slept and its socket may be dead.
export const STALE_HIDDEN_MS = 10000;

export function socketURL(location, code) {
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  return `${scheme}//${location.host}/api/rooms/${encodeURIComponent(code)}/ws`;
}

/**
 * Connect and authenticate. Callbacks:
 *  - onState(snapshot): every state message
 *  - onError(code): a message was refused; the connection stays
 *  - onEnd(reason): once, when the connection is over: the closed reason, the
 *    error code of a refused auth, or "lost" (also when the server does not
 *    answer in time). It does not reconnect.
 * Returns {send(message) -> false if not connected, close()}. close() is
 * silent.
 */
export function connectRoom({ url, token, onState, onError, onEnd, WebSocketImpl = globalThis.WebSocket, timers = globalThis }) {
  const ws = new WebSocketImpl(url);
  let authed = false; // a state has arrived
  let over = false;
  let waiting = null; // the timer for the next answer
  const settle = () => {
    timers.clearTimeout(waiting);
    waiting = null;
  };
  const stop = () => {
    over = true;
    settle();
    ws.close();
  };
  const end = (reason) => {
    if (over) return;
    stop();
    onEnd(reason);
  };
  const expect = (ms) => {
    waiting ??= timers.setTimeout(() => end("lost"), ms);
  };
  expect(AUTH_TIMEOUT_MS);
  ws.addEventListener("open", () => ws.send(JSON.stringify({ type: "auth", token })));
  ws.addEventListener("message", (event) => {
    if (over) return;
    let msg;
    try {
      msg = JSON.parse(event.data);
    } catch {
      return;
    }
    if (!msg) return;
    settle();
    if (msg.type === "state") {
      authed = true;
      onState(msg);
    } else if (msg.type === "error") {
      if (authed) onError(msg.code);
      else end(msg.code);
    } else if (msg.type === "closed") {
      end(msg.reason);
    }
  });
  ws.addEventListener("close", () => end("lost"));
  return {
    send(message) {
      if (over || !authed) return false;
      ws.send(JSON.stringify(message));
      expect(REPLY_TIMEOUT_MS);
      return true;
    },
    close: stop,
  };
}

/**
 * A connection that reconnects with backoff. Takes connectRoom's options, with
 * these differences:
 *  - onDown(reason): the connection is gone and is being reopened; the next
 *    onState means it is back. `reason` is null for a refresh after sleep.
 *  - onEnd(reason): it is over for good (see retryPlan)
 * Returns {send, close, wake(stale)}. Call wake when the page is seen again or
 * the network returns: a waiting retry happens now, and with `stale` a
 * connection that looks open is replaced too.
 */
export function keepRoom({ onState, onError, onDown, onEnd, random = Math.random, timers = globalThis, ...options }) {
  let conn = null;
  let retry = null; // the timer for the next try
  let attempt = 0;
  let held = false; // rate limited: waking does not shorten the wait
  let over = false;

  const open = () => {
    timers.clearTimeout(retry);
    retry = null;
    held = false;
    conn = connectRoom({
      ...options,
      timers,
      onState: (state) => {
        attempt = 0;
        onState(state);
      },
      onError,
      onEnd: (reason) => {
        const plan = retryPlan(reason);
        if (!plan) {
          over = true;
          onEnd(reason);
          return;
        }
        held = plan.minDelay > 0;
        retry = timers.setTimeout(open, Math.max(plan.minDelay, reconnectDelay(attempt++, random)));
        onDown(reason);
      },
    });
  };
  open();

  return {
    send: (message) => conn.send(message),
    wake(stale) {
      if (over || held) return;
      if (retry !== null) {
        attempt = 0;
        open();
      } else if (stale) {
        conn.close();
        onDown(null);
        open();
      }
    },
    close() {
      over = true;
      timers.clearTimeout(retry);
      conn.close();
    },
  };
}
