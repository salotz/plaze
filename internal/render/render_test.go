package render

import (
	"bytes"
	"strings"
	"testing"
)

func TestFlushPlainAddsBlankLine(t *testing.T) {
	var out bytes.Buffer
	w := &Writer{Out: &out, Opts: Options{ForcePlain: true}}
	_, _ = w.Write([]byte("hello from agent"))
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if got != "hello from agent\n\n" {
		t.Fatalf("got %q", got)
	}
}

func TestFlushPlainKeepsOneTrailingThenBlank(t *testing.T) {
	var out bytes.Buffer
	w := &Writer{Out: &out, Opts: Options{ForcePlain: true}}
	_, _ = w.Write([]byte("hello\n"))
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if out.String() != "hello\n\n" {
		t.Fatalf("got %q", out.String())
	}
}

func TestFlushPrettyRendersHeading(t *testing.T) {
	var out bytes.Buffer
	w := &Writer{Out: &out, Opts: Options{ForcePretty: true, Color: false}}
	_, _ = w.Write([]byte("# Title\n\nA paragraph."))
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	if !strings.Contains(got, "Title") {
		t.Fatalf("missing title: %q", got)
	}
	if !strings.HasSuffix(got, "\n\n") {
		t.Fatalf("missing blank line: %q", got)
	}
}

func TestFlushEmpty(t *testing.T) {
	var out bytes.Buffer
	w := &Writer{Out: &out, Opts: Options{ForcePlain: true}}
	if err := w.Flush(); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Fatalf("got %q", out.String())
	}
}
