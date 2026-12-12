// One connection to a seat. The seat token is the first message, never part of
// the URL. No DOM.

export function socketURL(location, code) {
  const scheme = location.protocol === "https:" ? "wss:" : "ws:";
  return `${scheme}//${location.host}/api/rooms/${encodeURIComponent(code)}/ws`;
}

/**
 * Connect and authenticate. Callbacks:
 *  - onState(snapshot): every state message
 *  - onError(code): a message was refused; the connection stays
 *  - onEnd(reason): once, when the connection is over: the closed reason, the
 *    error code of a refused auth, or "lost". It does not reconnect.
 * Returns {send(message) -> false if not connected, close()}. close() is
 * silent.
 */
export function connectRoom({ url, token, onState, onError, onEnd, WebSocketImpl = globalThis.WebSocket }) {
  const ws = new WebSocketImpl(url);
  let authed = false; // a state has arrived
  let over = false;
  const end = (reason) => {
    if (over) return;
    over = true;
    ws.close();
    onEnd(reason);
  };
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
      return true;
    },
    close() {
      over = true;
      ws.close();
    },
  };
}
