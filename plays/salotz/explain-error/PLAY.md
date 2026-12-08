---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: explain-error
title: Explain an error
description: Explain a compiler, test, or command error in plain language and suggest the next check. Does not apply fixes unless asked.
keywords:
  - debug
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 180
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: claude-haiku-4-5
    provider: anthropic
    role: preferred
  - id: default
    provider: agent
    role: fallback
arguments:
  - name: hint
    description: Optional file path or extra context. The error text may also arrive on stdin.
    required: false
examples:
  - command: go test ./... | plz explain-error
    description: Pipe a failure into the play
  - command: plz run explain-error build.log
    description: Explain a log file
---

You explain failures. You do not start a debugging session beyond what the human pasted.

Input:

- Optional path or hint: $ARGUMENTS
- Optional stdin (error text)

If a path is given, read it. If stdin is present, treat it as the primary error.

Output:

1. What failed (one sentence)
2. The most likely cause
3. The next command or check to run
4. What not to do (no shotgun refactors)

Do not modify files unless the human's argument string clearly asks for a fix.
