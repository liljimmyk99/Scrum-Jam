// Command wscheck is a throwaway WebSocket server for testing that upgrades
// get through the tunnel (docs/deploy.md). It accepts an RFC 6455 handshake,
// sends one text frame and closes. A test tool only, never part of the app.
package main

import (
	"crypto/sha1"
	"encoding/base64"
	"flag"
	"io"
	"log"
	"net/http"
	"strings"
	"time"
)

// guid is the fixed key suffix from RFC 6455 section 1.3.
const guid = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// message is the text frame sent; it must stay under 126 bytes.
const message = "wscheck ok"

func acceptKey(key string) string {
	sum := sha1.Sum([]byte(key + guid))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func hasToken(h http.Header, name, token string) bool {
	for _, v := range h.Values(name) {
		for _, t := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(t), token) {
				return true
			}
		}
	}
	return false
}

func handle(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Sec-WebSocket-Key")
	nonce, err := base64.StdEncoding.DecodeString(key)
	switch {
	case r.Method != http.MethodGet || !r.ProtoAtLeast(1, 1) ||
		!hasToken(r.Header, "Connection", "upgrade") || !hasToken(r.Header, "Upgrade", "websocket") ||
		err != nil || len(nonce) != 16:
		http.Error(w, "expected a WebSocket upgrade", http.StatusBadRequest)
		return
	case r.Header.Get("Sec-WebSocket-Version") != "13":
		w.Header().Set("Sec-WebSocket-Version", "13")
		http.Error(w, "unsupported WebSocket version", http.StatusUpgradeRequired)
		return
	}
	conn, rw, err := http.NewResponseController(w).Hijack()
	if err != nil {
		http.Error(w, "cannot upgrade", http.StatusInternalServerError)
		return
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, _ = rw.WriteString("HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + acceptKey(key) + "\r\n\r\n")
	// Unmasked server frames: a final text frame, then close with 1000.
	_, _ = rw.Write(append([]byte{0x81, byte(len(message))}, message...))
	_, _ = rw.Write([]byte{0x88, 0x02, 0x03, 0xe8})
	if err := rw.Flush(); err != nil {
		return
	}
	log.Print("upgraded and closed one connection")
	// Give the client a moment to answer the close before dropping TCP; curl
	// never does, so keep this short.
	_ = conn.SetReadDeadline(time.Now().Add(time.Second))
	_, _ = io.CopyN(io.Discard, rw, 512)
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8380", "address to listen on")
	flag.Parse()
	srv := &http.Server{Addr: *addr, Handler: http.HandlerFunc(handle), ReadHeaderTimeout: 5 * time.Second}
	log.Printf("wscheck listening on %s (Ctrl-C to stop)", *addr)
	log.Fatal(srv.ListenAndServe())
}
