---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: summarize
title: Summarize text
description: Short summary of a file or stdin. Small-model job. Print runtime-friendly via --print.
keywords:
  - writing
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 120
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
  - name: path
    description: Optional file to summarize. Otherwise use stdin.
    required: false
examples:
  - command: plz run summarize README.md
    description: Summarize a file
  - command: cat notes.txt | plz summarize --print
    description: Expand the prompt only
---

Summarize the input in at most 12 lines.

Source path: $ARGUMENTS

Rules:

- Prefer bullets.
- Keep proper nouns.
- No preamble ("here is a summary").
- If the input is empty, say so.
