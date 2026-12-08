// Package launch turns a resolved play into an ACP prompt turn.
package launch

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/salotz/plaze/internal/acp"
	"github.com/salotz/plaze/internal/model"
	"github.com/salotz/plaze/internal/play"
	"github.com/salotz/plaze/internal/render"
)

// Request is one launch.
type Request struct {
	Play          play.Play
	Args          []string
	CWD           string
	Stdin         string
	Model         model.Choice
	ACPCommand    []string
	Verbose       bool
	DryRun        bool
	PrintOnly     bool
	OverrideModel bool
	Render        render.Options
}

// Plan is what would be executed.
type Plan struct {
	Runtime string
	Mode    string
	Command []string
	Prompt  string
	CWD     string
}

// Result is a completed (or dry-run) launch.
type Result struct {
	Plan Plan
}

// IO is process streams.
type IO struct {
	In  io.Reader
	Out io.Writer
	Err io.Writer
}

// Prepare builds the prompt and argv without running.
func Prepare(req Request) (Plan, error) {
	if req.CWD == "" {
		req.CWD = play.DefaultCWD()
	}
	body := play.Expand(req.Play, play.ExpandContext{
		Args:  req.Args,
		CWD:   req.CWD,
		Stdin: req.Stdin,
	})
	prompt := composePrompt(req.Play, body, req)
	cmd := req.ACPCommand
	if len(cmd) == 0 {
		cmd = []string{"goose", "acp"}
	}
	return Plan{
		Runtime: play.RuntimeACP,
		Mode:    req.Play.Mode,
		Prompt:  prompt,
		CWD:     req.CWD,
		Command: cmd,
	}, nil
}

// Run executes the plan. DryRun and PrintOnly do not start an agent.
func Run(ctx context.Context, streams IO, req Request) (Result, error) {
	plan, err := Prepare(req)
	if err != nil {
		return Result{}, err
	}
	res := Result{Plan: plan}
	if req.DryRun {
		return res, nil
	}

	w := &render.Writer{Out: streams.Out, Opts: req.Render}
	if req.PrintOnly {
		_, _ = io.WriteString(w, plan.Prompt)
		return res, w.Flush()
	}

	env := append([]string{}, os.Environ()...)
	env = append(env, "GOOSE_SANDBOX_QUIET=1", "GOOSE_MODE=auto")
	if req.OverrideModel && req.Model.Model.ID != "" && req.Model.Model.ID != "default" {
		env = append(env, "GOOSE_MODEL="+req.Model.Model.ID)
		if req.Model.Model.Provider != "" && req.Model.Model.Provider != "agent" && req.Model.Model.Provider != "goose" {
			env = append(env, "GOOSE_PROVIDER="+req.Model.Model.Provider)
		}
	}

	err = acp.Run(ctx, acp.Options{
		Command: plan.Command,
		CWD:     plan.CWD,
		Prompt:  plan.Prompt,
		Env:     env,
		Verbose: req.Verbose,
		Out:     w,
		Err:     streams.Err,
	})
	flushErr := w.Flush()
	if err != nil {
		return res, err
	}
	return res, flushErr
}

func composePrompt(p play.Play, body string, req Request) string {
	var b strings.Builder
	b.WriteString(body)
	b.WriteString("\n")
	if len(req.Args) > 0 || strings.TrimSpace(req.Stdin) != "" {
		b.WriteString("\n---\nLaunch context\n")
		b.WriteString("Play: ")
		b.WriteString(p.FQ())
		b.WriteString("\nWorking directory: ")
		b.WriteString(req.CWD)
		b.WriteString("\n")
		if len(req.Args) > 0 {
			b.WriteString("Arguments:\n")
			for i, a := range req.Args {
				fmt.Fprintf(&b, "  $%d = %s\n", i+1, a)
			}
		}
		if strings.TrimSpace(req.Stdin) != "" {
			b.WriteString("\nStdin:\n")
			b.WriteString(req.Stdin)
			if !strings.HasSuffix(req.Stdin, "\n") {
				b.WriteString("\n")
			}
		}
	}
	return b.String()
}
