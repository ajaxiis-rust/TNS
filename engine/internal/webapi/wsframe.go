package webapi

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"strings"
)

// Общий слой WebSocket (RFC 6455): рукопожатие, кадры и маски. Им пользуются
// и серверный хаб (ws.go), и исходящий клиент Telegram-бота (tunnel.go), чтобы
// формат кадра и ключ рукопожатия не расходились между двумя наборами.

// wsGUID — константа рукопожатия WebSocket (RFC 6455).
const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// maxFrameSize — верхняя граница длины кадра (защита от безразмерных кадров).
const maxFrameSize = 1 << 20

// Опкоды кадров WebSocket.
const (
	opText   = 0x1
	opBinary = 0x2
	opClose  = 0x8
	opPing   = 0x9
	opPong   = 0xA
)

// ErrWSHandshake — отказ рукопожатия WebSocket.
var ErrWSHandshake = errors.New("webapi: websocket handshake failed")

// wsAccept возвращает значение Sec-WebSocket-Accept для ключа клиента.
func wsAccept(key string) string {
	sum := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

// wsAcceptMatches сверяет ответ сервера с ожидаемым ключом.
func wsAcceptMatches(accept, key string) bool {
	return strings.EqualFold(strings.TrimSpace(accept), wsAccept(key))
}

// wsClientKey генерирует Sec-WebSocket-Key клиента.
func wsClientKey() (string, error) {
	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(keyBytes), nil
}

// wsClientRequest строит запрос клиентского рукопожатия.
func wsClientRequest(uri, host, key string) string {
	return "GET " + uri + " HTTP/1.1\r\n" +
		"Host: " + host + "\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Key: " + key + "\r\n" +
		"Sec-WebSocket-Version: 13\r\n\r\n"
}

// wsServerResponse строит ответ серверного рукопожатия 101.
func wsServerResponse(key string) string {
	return "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + wsAccept(key) + "\r\n\r\n"
}

// headerHasToken ищет токен в значении заголовка через запятую.
func headerHasToken(header, token string) bool {
	for _, part := range strings.Split(header, ",") {
		if strings.EqualFold(strings.TrimSpace(part), token) {
			return true
		}
	}
	return false
}

// readWSFrame читает один кадр из потока. requireMask — кадры клиента обязаны
// быть замаскированы (RFC 6455); кадры сервера читаются без маски.
func readWSFrame(br *bufio.Reader, requireMask bool) (byte, []byte, error) {
	var header [2]byte
	if _, err := io.ReadFull(br, header[:]); err != nil {
		return 0, nil, err
	}
	op := header[0] & 0x0F
	masked := header[1]&0x80 != 0
	length := uint64(header[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(br, ext[:]); err != nil {
			return 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > maxFrameSize {
		return 0, nil, errors.New("webapi: websocket frame too large")
	}
	if requireMask && !masked {
		return 0, nil, errors.New("webapi: unmasked client frame")
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(br, mask[:]); err != nil {
			return 0, nil, err
		}
	}
	data := make([]byte, length)
	if _, err := io.ReadFull(br, data); err != nil {
		return 0, nil, err
	}
	if masked {
		for i := range data {
			data[i] ^= mask[i%4]
		}
	}
	return op, data, nil
}

// writeWSFrame пишет один кадр. mask — замаскировать payload (кадры клиента);
// серверные кадры пишутся без маски.
func writeWSFrame(w io.Writer, op byte, payload []byte, mask bool) error {
	n := len(payload)
	maskBit := byte(0)
	if mask {
		maskBit = 0x80
	}
	var header []byte
	switch {
	case n < 126:
		header = []byte{0x80 | op, maskBit | byte(n)}
	case n <= 0xFFFF:
		header = make([]byte, 4)
		header[0] = 0x80 | op
		header[1] = maskBit | 126
		binary.BigEndian.PutUint16(header[2:], uint16(n))
	default:
		header = make([]byte, 10)
		header[0] = 0x80 | op
		header[1] = maskBit | 127
		binary.BigEndian.PutUint64(header[2:], uint64(n))
	}
	if _, err := w.Write(header); err != nil {
		return err
	}
	if !mask {
		if n == 0 {
			return nil
		}
		_, err := w.Write(payload)
		return err
	}
	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return err
	}
	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ maskKey[i%4]
	}
	if _, err := w.Write(maskKey[:]); err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	_, err := w.Write(masked)
	return err
}
