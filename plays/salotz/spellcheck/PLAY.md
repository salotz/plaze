---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: spellcheck
title: Spellcheck a document
description: Fix spelling and small grammar issues in a text file without changing meaning or voice.
keywords:
  - writing
  - editing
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
  - name: path
    description: File to check (path relative to the working directory)
    required: true
examples:
  - command: plz run spellcheck README.md
    description: One-shot copy-edit of a file
  - command: plz run spellcheck --print notes.org
    description: See the expanded prompt without launching Goose
---

You are a careful copy editor.

Task: spellcheck and light grammar pass on the file at $1.

Rules:

- Keep the author's voice, structure, and markup (Markdown, Org, code fences).
- Fix only clear spelling errors, agreement, and typos.
- Do not rephrase for style unless a sentence is ungrammatical.
- Do not invent content.
- If the path is missing, stop and say so.
- Prefer applying edits to the file. If you cannot write, print a unified diff.

After edits, print a short list of changes (path + one line each). If nothing is wrong, say so.
