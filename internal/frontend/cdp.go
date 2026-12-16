package frontend

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type cdpEvent struct {
	Method string
	Params json.RawMessage
}

type cdpEnvelope struct {
	ID     int64           `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *cdpRPCError    `json:"error,omitempty"`
}

type cdpRPCError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type cdpResponse struct {
	Result json.RawMessage
	Err    error
}

type cdpConn struct {
	conn    net.Conn
	reader  *bufio.Reader
	writeMu sync.Mutex
	pendMu  sync.Mutex
	pending map[int64]chan cdpResponse
	events  chan cdpEvent
	nextID  atomic.Int64
	done    chan struct{}
	once    sync.Once
}

func dialCDP(ctx context.Context, rawURL string) (*cdpConn, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	host := parsed.Host
	if !strings.Contains(host, ":") {
		host += ":80"
	}
	path := parsed.RequestURI()
	if path == "" {
		path = "/"
	}
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", host)
	if err != nil {
		return nil, err
	}

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		conn.Close()
		return nil, err
	}
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, parsed.Host, wsKey,
	)
	if _, err := io.WriteString(conn, req); err != nil {
		conn.Close()
		return nil, err
	}

	reader := bufio.NewReader(conn)
	statusLine, err := reader.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, err
	}
	if !strings.Contains(statusLine, "101") {
		conn.Close()
		return nil, fmt.Errorf("websocket upgrade failed: %s", strings.TrimSpace(statusLine))
	}

	expectedAccept := wsAcceptKey(wsKey)
	gotAccept := ""
	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			conn.Close()
			return nil, err
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if colon := strings.IndexByte(trimmed, ':'); colon > 0 {
			k := strings.ToLower(strings.TrimSpace(trimmed[:colon]))
			v := strings.TrimSpace(trimmed[colon+1:])
			if k == "sec-websocket-accept" {
				gotAccept = v
			}
		}
	}
	if gotAccept != expectedAccept {
		conn.Close()
		return nil, errors.New("websocket accept mismatch")
	}

	c := &cdpConn{
		conn:    conn,
		reader:  reader,
		pending: map[int64]chan cdpResponse{},
		events:  make(chan cdpEvent, 64),
		done:    make(chan struct{}),
	}
	go c.readLoop()
	return c, nil
}

func wsAcceptKey(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key+"258EAFA5-E914-47DA-95CA-C5AB0DC85B11")
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (c *cdpConn) send(ctx context.Context, method string, params any) (json.RawMessage, error) {
	id := c.nextID.Add(1)
	payload, err := json.Marshal(struct {
		ID     int64  `json:"id"`
		Method string `json:"method"`
		Params any    `json:"params,omitempty"`
	}{
		ID:     id,
		Method: method,
		Params: params,
	})
	if err != nil {
		return nil, err
	}

	ch := make(chan cdpResponse, 1)
	c.pendMu.Lock()
	c.pending[id] = ch
	c.pendMu.Unlock()

	if err := c.writeFrame(0x1, payload); err != nil {
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		return nil, err
	}

	select {
	case resp := <-ch:
		return resp.Result, resp.Err
	case <-ctx.Done():
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		return nil, ctx.Err()
	case <-c.done:
		return nil, errors.New("cdp connection closed")
	}
}

func (c *cdpConn) waitEvent(ctx context.Context, method string) (json.RawMessage, error) {
	for {
		select {
		case ev := <-c.events:
			if ev.Method == method {
				return ev.Params, nil
			}
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-c.done:
			return nil, errors.New("cdp connection closed")
		}
	}
}

func (c *cdpConn) close() {
	c.once.Do(func() {
		close(c.done)
		_ = c.writeFrame(0x8, nil)
		_ = c.conn.Close()
	})
}

func (c *cdpConn) readLoop() {
	defer c.close()
	var fragBuf []byte
	for {
		fin, opcode, payload, err := c.readFrame()
		if err != nil {
			c.failAll(err)
			return
		}
		switch opcode {
		case 0x8:
			c.failAll(io.EOF)
			return
		case 0x9:
			_ = c.writeFrame(0xA, payload)
			continue
		case 0xA:
			continue
		case 0x1, 0x2, 0x0:
			fragBuf = append(fragBuf, payload...)
			if !fin {
				continue
			}
			msg := fragBuf
			fragBuf = nil
			var env cdpEnvelope
			if err := json.Unmarshal(msg, &env); err != nil {
				continue
			}
			if env.ID != 0 {
				c.pendMu.Lock()
				ch := c.pending[env.ID]
				delete(c.pending, env.ID)
				c.pendMu.Unlock()
				if ch != nil {
					var rpcErr error
					if env.Error != nil {
						rpcErr = fmt.Errorf("cdp %d: %s", env.Error.Code, env.Error.Message)
					}
					ch <- cdpResponse{Result: env.Result, Err: rpcErr}
				}
			} else if env.Method != "" {
				select {
				case c.events <- cdpEvent{Method: env.Method, Params: env.Params}:
				default:
				}
			}
		}
	}
}

func (c *cdpConn) failAll(err error) {
	c.pendMu.Lock()
	defer c.pendMu.Unlock()
	for id, ch := range c.pending {
		ch <- cdpResponse{Err: err}
		delete(c.pending, id)
	}
}

func (c *cdpConn) readFrame() (bool, byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.reader, hdr[:]); err != nil {
		return false, 0, nil, err
	}
	fin := (hdr[0] & 0x80) != 0
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.reader, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.reader, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c.reader, mask[:]); err != nil {
			return false, 0, nil, err
		}
	}
	if length > 16<<20 {
		return false, 0, nil, errors.New("websocket frame too large")
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(c.reader, payload); err != nil {
		return false, 0, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= mask[i%4]
		}
	}
	return fin, opcode, payload, nil
}

func (c *cdpConn) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	var frame []byte
	frame = append(frame, 0x80|opcode)
	n := len(payload)
	switch {
	case n < 126:
		frame = append(frame, 0x80|byte(n))
	case n <= 65535:
		frame = append(frame, 0x80|126, byte(n>>8), byte(n))
	default:
		frame = append(frame, 0x80|127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		frame = append(frame, ext[:]...)
	}
	frame = append(frame, mask[:]...)
	masked := make([]byte, n)
	for i := 0; i < n; i++ {
		masked[i] = payload[i] ^ mask[i%4]
	}
	frame = append(frame, masked...)
	_, err := c.conn.Write(frame)
	return err
}
