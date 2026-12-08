// Package render writes agent replies for a TTY or a pipe.
package render

import (
	"bytes"
	"io"
	"os"
	"strings"

	"github.com/charmbracelet/glamour"
	"golang.org/x/term"
)

// Options control how a reply is written.
type Options struct {
	// Color is false when --no-color or NO_COLOR.
	Color bool
	// ForcePretty renders Markdown even if Out is not a TTY.
	ForcePretty bool
	// ForcePlain writes raw Markdown even if Out is a TTY.
	ForcePlain bool
}

// Writer collects agent text, then Flush writes it for the destination.
type Writer struct {
	Out  io.Writer
	Opts Options
	buf  bytes.Buffer
}

func (w *Writer) Write(p []byte) (int, error) {
	return w.buf.Write(p)
}

// Flush writes the collected reply. Always ends with a blank line so a
// following shell prompt is not jammed against the last answer line.
func (w *Writer) Flush() error {
	raw := w.buf.Bytes()
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	text := string(raw)
	if w.pretty() {
		rendered, err := glamour.Render(text, style(w.Opts.Color && colorOK()))
		if err == nil {
			text = rendered
		}
	}
	text = strings.TrimRight(text, "\n") + "\n\n"
	_, err := io.WriteString(w.Out, text)
	return err
}

func (w *Writer) pretty() bool {
	if w.Opts.ForcePlain {
		return false
	}
	if w.Opts.ForcePretty {
		return true
	}
	return IsTTY(w.Out)
}

// IsTTY is true when w is an interactive terminal.
func IsTTY(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}

func colorOK() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("TERM") == "dumb" {
		return false
	}
	return true
}

func style(color bool) string {
	if color {
		return "auto"
	}
	return "notty"
}
