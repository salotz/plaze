---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: journal-capture
title: Journal capture
description: Turn messy notes or stdin into clean journal bullets. Does not write Denote files unless a path is given and the human asked to write.
keywords:
  - pim
  - writing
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
  - name: notes
    description: Optional file of raw notes. Stdin is also accepted.
    required: false
examples:
  - command: plz run journal-capture scratch.txt
    description: Clean up a scratch file
  - command: echo "talked to X about Y" | plz journal-capture
    description: Capture from a pipe
---

Turn the input into journal bullets a human can paste into a daily note.

Input path: $ARGUMENTS
Stdin may hold the raw notes.

Output:

- Short bullets (actions, decisions, facts)
- A `TODO` line for any open loop
- No em dash characters
- No invented meetings or people

Do not create or rename Denote files unless the argument string explicitly includes a destination path and the word write.
