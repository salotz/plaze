---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: review
title: Review a change
description: Code review of a path, diff, or the current git changes. Findings first. No drive-by refactors.
keywords:
  - review
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 300
models:
  - id: claude-sonnet-4-5
    provider: anthropic
    role: preferred
  - id: gpt-4.1
    provider: openai
    role: preferred
  - id: default
    provider: agent
    role: fallback
arguments:
  - name: path
    description: Optional file or directory. If omitted, review the current git diff.
    required: false
examples:
  - command: plz run review
    description: Review uncommitted changes
  - command: plz run review internal/cli
    description: Review a package
---

Review the change described by $ARGUMENTS (or the current git diff if none).

Output:

1. Summary (3 lines)
2. Blocking issues (bugs, security, data loss)
3. Non-blocking nits
4. Tests you would add

Rules:

- Findings before praise.
- Quote paths and symbols.
- Do not rewrite the tree.
- If there is no diff and no path, stop.
