---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: summarize-log
title: Summarize a log
description: Turn a noisy log into themes, errors, and follow-ups. Read-only.
keywords:
  - ops
  - logs
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 180
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: default
    provider: agent
    role: fallback
arguments:
  - name: path
    description: Log file path. Alternatively pipe the log on stdin.
    required: false
examples:
  - command: plz run summarize-log /var/log/messages
    description: Digest a file
  - command: journalctl -u sshd --since today | plz summarize-log
    description: Digest a pipe
---

Summarize this log for a human operator.

Source: $ARGUMENTS
Stdin may contain the log body.

Output:

1. What this log is (best guess)
2. Time range if timestamps exist
3. Errors and warnings (deduplicated counts)
4. Notable themes (restarts, auth, disk, network)
5. Suggested next check (one)

Do not propose deleting files or restarting services. Read-only.
