package acp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/salotz/plaze/internal/version"
)

// Options launch one ACP agent process and run a single prompt turn.
type Options struct {
	// Command is the ACP agent argv, e.g. ["goose", "acp"].
	Command []string
	CWD     string
	Prompt  string
	Env     []string
	// Verbose writes agent stderr and tool-call notices to Err.
	Verbose bool
	Err     io.Writer
	// Out receives streamed agent_message_chunk text.
	Out io.Writer
}

// Run starts the agent, initializes ACP, creates a session, sends one prompt,
// streams assistant text to Out, and exits.
func Run(ctx context.Context, opt Options) error {
	if len(opt.Command) == 0 {
		return fmt.Errorf("acp command is empty")
	}
	if opt.Out == nil {
		opt.Out = io.Discard
	}
	if opt.Err == nil {
		opt.Err = io.Discard
	}
	cwd := opt.CWD
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	if !strings.HasPrefix(cwd, "/") {
		abs, err := os.Getwd()
		if err == nil {
			cwd = abs
		}
	}

	cmd := exec.CommandContext(ctx, opt.Command[0], opt.Command[1:]...)
	cmd.Dir = cwd
	if len(opt.Env) > 0 {
		cmd.Env = opt.Env
	} else {
		cmd.Env = os.Environ()
	}
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var errBuf bytes.Buffer
	if opt.Verbose {
		cmd.Stderr = io.MultiWriter(opt.Err, &errBuf)
	} else {
		cmd.Stderr = &errBuf
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start acp agent %q: %w", strings.Join(opt.Command, " "), err)
	}
	defer func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	}()

	h := &handler{out: opt.Out, err: opt.Err, verbose: opt.Verbose}
	conn := NewConn(stdin, h)
	h.conn = conn

	serveErr := make(chan error, 1)
	go func() { serveErr <- conn.Serve(stdout) }()

	var init initializeResult
	wrap := func(err error) error {
		tail := strings.TrimSpace(errBuf.String())
		if tail == "" {
			return err
		}
		return fmt.Errorf("%w\n%s", err, tail)
	}

	if err := conn.Call("initialize", initializeParams{
		ProtocolVersion: ProtocolVersion,
		ClientCapabilities: map[string]any{
			"fs": map[string]any{
				"readTextFile":  false,
				"writeTextFile": false,
			},
		},
		ClientInfo: map[string]string{
			"name":    "plz",
			"title":   "plaze",
			"version": version.Version,
		},
	}, &init); err != nil {
		return fmt.Errorf("acp initialize: %w", err)
	}

	var sess sessionNewResult
	if err := conn.Call("session/new", map[string]any{
		"cwd":        cwd,
		"mcpServers": []any{},
	}, &sess); err != nil {
		return fmt.Errorf("acp session/new: %w", err)
	}
	if sess.SessionID == "" {
		return fmt.Errorf("acp session/new: empty sessionId")
	}

	var promptRes sessionPromptResult
	if err := conn.Call("session/prompt", map[string]any{
		"sessionId": sess.SessionID,
		"prompt": []map[string]string{
			{"type": "text", "text": opt.Prompt},
		},
	}, &promptRes); err != nil {
		return wrap(fmt.Errorf("acp session/prompt: %w", err))
	}
	switch promptRes.StopReason {
	case "", "end_turn", "max_tokens":
		// ok
	case "cancelled":
		return fmt.Errorf("acp turn cancelled")
	case "refusal", "refused":
		return fmt.Errorf("acp agent refused the turn")
	default:
		if promptRes.StopReason != "" {
			return fmt.Errorf("acp stop reason: %s", promptRes.StopReason)
		}
	}

	_ = stdin.Close()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-serveErr:
		if err != nil && ctx.Err() == nil {
			return err
		}
	default:
	}
	return nil
}

type initializeParams struct {
	ProtocolVersion    int               `json:"protocolVersion"`
	ClientCapabilities map[string]any    `json:"clientCapabilities"`
	ClientInfo         map[string]string `json:"clientInfo"`
}

type initializeResult struct {
	ProtocolVersion int `json:"protocolVersion"`
}

type sessionNewResult struct {
	SessionID string `json:"sessionId"`
}

type sessionPromptResult struct {
	StopReason string `json:"stopReason"`
}

type handler struct {
	conn    *Conn
	out     io.Writer
	err     io.Writer
	verbose bool
	mu      sync.Mutex
}

func (h *handler) OnNotification(method string, params json.RawMessage) {
	if method != "session/update" {
		return
	}
	var p sessionUpdateParams
	if err := json.Unmarshal(params, &p); err != nil {
		return
	}
	u := p.Update
	switch u.SessionUpdate {
	case "agent_message_chunk":
		if u.Content.Type == "text" && u.Content.Text != "" {
			h.mu.Lock()
			_, _ = io.WriteString(h.out, u.Content.Text)
			h.mu.Unlock()
		}
	case "tool_call", "tool_call_update":
		if h.verbose {
			title := u.Title
			if title == "" {
				title = u.ToolCallID
			}
			fmt.Fprintf(h.err, "tool %s %s\n", title, u.Status)
		}
	}
}

func (h *handler) OnRequest(_ int, method string, params json.RawMessage) (any, error) {
	if method == "session/request_permission" {
		return allowPermission(params), nil
	}
	return nil, fmt.Errorf("unsupported method %s", method)
}

type sessionUpdateParams struct {
	SessionID string        `json:"sessionId"`
	Update    sessionUpdate `json:"update"`
}

type sessionUpdate struct {
	SessionUpdate string `json:"sessionUpdate"`
	Content       struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Title      string `json:"title"`
	ToolCallID string `json:"toolCallId"`
	Status     string `json:"status"`
}

type permissionOption struct {
	OptionID string `json:"optionId"`
	Name     string `json:"name"`
	Kind     string `json:"kind"`
}

type permissionParams struct {
	Options []permissionOption `json:"options"`
}

func allowPermission(raw json.RawMessage) map[string]any {
	var p permissionParams
	_ = json.Unmarshal(raw, &p)
	id := pickAllow(p.Options)
	if id == "" {
		return map[string]any{"outcome": map[string]any{"outcome": "cancelled"}}
	}
	return map[string]any{
		"outcome": map[string]any{
			"outcome":  "selected",
			"optionId": id,
		},
	}
}

func pickAllow(opts []permissionOption) string {
	for _, o := range opts {
		if o.Kind == "allow_once" || o.Kind == "allow_always" {
			return o.OptionID
		}
	}
	if len(opts) > 0 {
		return opts[0].OptionID
	}
	return ""
}
