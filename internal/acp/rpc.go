// Package acp is a small Agent Client Protocol (JSON-RPC 2.0 NDJSON) client.
//
// It talks to any ACP agent over stdio. Goose (`goose acp`) is the default
// agent plaze launches; the protocol is not Goose-specific.
//
// Protocol docs: https://agentclientprotocol.com/protocol/v1/overview
package acp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"sync"
)

const jsonRPCVersion = "2.0"

// PROTOCOL_VERSION is ACP major version 1 (initialize.protocolVersion).
const ProtocolVersion = 1

type request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int            `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e rpcError) Error() string {
	return fmt.Sprintf("acp rpc %d: %s", e.Code, e.Message)
}

type pending struct {
	ch chan response
}

// Conn is one NDJSON JSON-RPC connection.
type Conn struct {
	w       io.Writer
	mu      sync.Mutex
	nextID  int
	pending map[int]*pending
	handler Incoming
}

// Incoming handles agent-originated requests and notifications.
type Incoming interface {
	OnNotification(method string, params json.RawMessage)
	OnRequest(id int, method string, params json.RawMessage) (result any, err error)
}

// NewConn writes requests to w. Call Serve with the reader side.
func NewConn(w io.Writer, h Incoming) *Conn {
	return &Conn{
		w:       w,
		nextID:  1,
		pending: map[int]*pending{},
		handler: h,
	}
}

// Call sends a request and waits for the matching response.
func (c *Conn) Call(method string, params any, result any) error {
	c.mu.Lock()
	id := c.nextID
	c.nextID++
	p := &pending{ch: make(chan response, 1)}
	c.pending[id] = p
	c.mu.Unlock()

	if err := c.write(request{JSONRPC: jsonRPCVersion, ID: id, Method: method, Params: params}); err != nil {
		c.mu.Lock()
		delete(c.pending, id)
		c.mu.Unlock()
		return err
	}
	resp := <-p.ch
	if resp.Error != nil {
		return resp.Error
	}
	if result == nil || len(resp.Result) == 0 || string(resp.Result) == "null" {
		return nil
	}
	return json.Unmarshal(resp.Result, result)
}

// Reply sends a JSON-RPC result for an agent request.
func (c *Conn) Reply(id int, result any) error {
	msg := struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int    `json:"id"`
		Result  any    `json:"result"`
	}{JSONRPC: jsonRPCVersion, ID: id, Result: result}
	return c.write(msg)
}

// ReplyError sends a JSON-RPC error for an agent request.
func (c *Conn) ReplyError(id int, code int, message string) error {
	msg := struct {
		JSONRPC string   `json:"jsonrpc"`
		ID      int      `json:"id"`
		Error   rpcError `json:"error"`
	}{JSONRPC: jsonRPCVersion, ID: id, Error: rpcError{Code: code, Message: message}}
	return c.write(msg)
}

func (c *Conn) write(v any) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = c.w.Write(append(raw, '\n'))
	return err
}

func (c *Conn) failAll(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	msg := err.Error()
	for id, p := range c.pending {
		p.ch <- response{Error: &rpcError{Code: -1, Message: msg}}
		delete(c.pending, id)
	}
}

func (c *Conn) dispatch(line []byte) {
	var msg response
	if err := json.Unmarshal(line, &msg); err != nil {
		return
	}
	switch {
	case msg.Method != "" && msg.ID != nil:
		if c.handler == nil {
			_ = c.ReplyError(*msg.ID, -32601, "method not found")
			return
		}
		id := *msg.ID
		method := msg.Method
		params := msg.Params
		go func() {
			res, err := c.handler.OnRequest(id, method, params)
			if err != nil {
				_ = c.ReplyError(id, -32000, err.Error())
				return
			}
			_ = c.Reply(id, res)
		}()
	case msg.Method != "" && msg.ID == nil:
		if c.handler != nil {
			c.handler.OnNotification(msg.Method, msg.Params)
		}
	case msg.ID != nil:
		c.mu.Lock()
		p := c.pending[*msg.ID]
		if p != nil {
			delete(c.pending, *msg.ID)
		}
		c.mu.Unlock()
		if p != nil {
			p.ch <- msg
		}
	}
}

// Serve reads ACP messages until EOF. Supports NDJSON and LSP Content-Length.
// Non-JSON noise on the stream is skipped.
func (c *Conn) Serve(r io.Reader) error {
	defer c.failAll(io.EOF)
	br := bufio.NewReader(r)
	for {
		b, err := br.ReadByte()
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if b == ' ' || b == '\n' || b == '\r' || b == '\t' {
			continue
		}
		if err := br.UnreadByte(); err != nil {
			return err
		}
		peek, _ := br.Peek(16)
		if bytes.HasPrefix(bytes.ToLower(peek), []byte("content-length:")) {
			if err := c.readContentLength(br); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			continue
		}
		line, err := br.ReadBytes('\n')
		if err != nil && len(line) == 0 {
			if err == io.EOF {
				return nil
			}
			return err
		}
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		c.dispatch(line)
	}
}

func (c *Conn) readContentLength(br *bufio.Reader) error {
	var n int
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			return err
		}
		line = strings.TrimSpace(line)
		if line == "" {
			break
		}
		low := strings.ToLower(line)
		if strings.HasPrefix(low, "content-length:") {
			fmt.Sscanf(strings.TrimSpace(line[len("Content-Length:"):]), "%d", &n)
		}
	}
	if n <= 0 {
		return nil
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(br, buf); err != nil {
		return err
	}
	c.dispatch(buf)
	return nil
}
