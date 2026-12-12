package main

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// Key and accept value from RFC 6455 section 1.3.
const (
	sampleKey    = "dGhlIHNhbXBsZSBub25jZQ=="
	sampleAccept = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
)

func TestUpgrade(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(handle))
	defer srv.Close()
	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	_, err = io.WriteString(conn, "GET / HTTP/1.1\r\nHost: x\r\nConnection: keep-alive, Upgrade\r\n"+
		"Upgrade: websocket\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: "+sampleKey+"\r\n\r\n")
	if err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(conn)
	res, err := http.ReadResponse(br, nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusSwitchingProtocols || res.Header.Get("Sec-WebSocket-Accept") != sampleAccept ||
		res.Header.Get("Upgrade") != "websocket" || res.Header.Get("Connection") != "Upgrade" {
		t.Fatalf("got %d %v", res.StatusCode, res.Header)
	}
	frames, err := io.ReadAll(br) // returns once the server closes
	if err != nil {
		t.Fatal(err)
	}
	want := "\x81\x0a" + message + "\x88\x02\x03\xe8"
	if string(frames) != want {
		t.Fatalf("frames %q, want %q", frames, want)
	}
}

func TestRejected(t *testing.T) {
	good := map[string]string{"Connection": "Upgrade", "Upgrade": "websocket", "Sec-WebSocket-Version": "13", "Sec-WebSocket-Key": sampleKey}
	cases := []struct {
		header, value string
		want          int
	}{
		{"Connection", "keep-alive", 400},
		{"Upgrade", "h2c", 400},
		{"Sec-WebSocket-Key", "", 400},
		{"Sec-WebSocket-Key", "c2hvcnQ=", 400},
		{"Sec-WebSocket-Version", "8", 426},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/", nil)
		for k, v := range good {
			req.Header.Set(k, v)
		}
		req.Header.Set(tc.header, tc.value)
		rec := httptest.NewRecorder()
		handle(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s=%q: %d, want %d", tc.header, tc.value, rec.Code, tc.want)
		}
	}
}
