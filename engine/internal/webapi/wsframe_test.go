package webapi

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

// TestWSAcceptKnownKey — ключ из примера RFC 6455 даёт известный ответ.
func TestWSAcceptKnownKey(t *testing.T) {
	const key = "dGhlIHNhbXBsZSBub25jZQ=="
	const want = "s3pPLMBiTxaQ9kYGzzhZRbK+xOo="
	if got := wsAccept(key); got != want {
		t.Fatalf("wsAccept = %q, want %q", got, want)
	}
	if !wsAcceptMatches(want, key) {
		t.Fatal("wsAcceptMatches не принял ответ сервера")
	}
	if wsAcceptMatches("bad", key) {
		t.Fatal("wsAcceptMatches принял чужой ответ")
	}
}

// TestWSServerResponse — серверный ответ несёт 101 и тот же accept.
func TestWSServerResponse(t *testing.T) {
	resp := wsServerResponse("key-1")
	if !strings.Contains(resp, "101 Switching Protocols") ||
		!strings.Contains(resp, "Sec-WebSocket-Accept: "+wsAccept("key-1")) {
		t.Fatalf("wsServerResponse = %q", resp)
	}
}

// TestWSClientHandshake — ключ клиента и запрос рукопожатия в одном слое.
func TestWSClientHandshake(t *testing.T) {
	key, err := wsClientKey()
	if err != nil {
		t.Fatalf("wsClientKey: %v", err)
	}
	raw, err := base64.StdEncoding.DecodeString(key)
	if err != nil || len(raw) != 16 {
		t.Fatalf("wsClientKey = %q (%d байт), want 16 случайных байт", key, len(raw))
	}
	req := wsClientRequest("/ws", "127.0.0.1:8720", key)
	for _, want := range []string{"GET /ws HTTP/1.1", "Sec-WebSocket-Key: " + key, "Sec-WebSocket-Version: 13"} {
		if !strings.Contains(req, want) {
			t.Fatalf("wsClientRequest без %q: %q", want, req)
		}
	}
}

// TestWSFrameRoundTrip — кадры проходят и в серверной, и в клиентской маске;
// сервер отвергает незамаскированный клиентский кадр.
func TestWSFrameRoundTrip(t *testing.T) {
	for _, payload := range [][]byte{
		[]byte("hello"),
		bytes.Repeat([]byte{'x'}, 200),
		bytes.Repeat([]byte{'y'}, 70000),
	} {
		var server bytes.Buffer
		if err := writeWSFrame(&server, opText, payload, false); err != nil {
			t.Fatalf("writeWSFrame(server): %v", err)
		}
		if server.Bytes()[1]&0x80 != 0 {
			t.Fatal("серверный кадр замаскирован")
		}
		op, data, err := readWSFrame(bufio.NewReader(&server), false)
		if err != nil || op != opText || !bytes.Equal(data, payload) {
			t.Fatalf("readWSFrame(server) = %d, %d байт, %v; want %d, %d", op, len(data), err, opText, len(payload))
		}

		var client bytes.Buffer
		if err := writeWSFrame(&client, opText, payload, true); err != nil {
			t.Fatalf("writeWSFrame(client): %v", err)
		}
		if client.Bytes()[1]&0x80 == 0 {
			t.Fatal("клиентский кадр не замаскирован")
		}
		op, data, err = readWSFrame(bufio.NewReader(&client), true)
		if err != nil || op != opText || !bytes.Equal(data, payload) {
			t.Fatalf("readWSFrame(client) = %d, %d байт, %v; want %d, %d", op, len(data), err, opText, len(payload))
		}
	}

	var unmasked bytes.Buffer
	if err := writeWSFrame(&unmasked, opText, []byte("x"), false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readWSFrame(bufio.NewReader(&unmasked), true); err == nil {
		t.Fatal("readWSFrame принял незамаскированный клиентский кадр")
	}
}
