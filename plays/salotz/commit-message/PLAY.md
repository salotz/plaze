---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: commit-message
title: Write a commit message
description: Propose a conventional commit message from the current git diff. Does not commit.
keywords:
  - git
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 120
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: default
    provider: agent
    role: fallback
examples:
  - command: plz run commit-message
    description: Message from staged + unstaged diff
---

Write a git commit message for the current working tree.

Steps:

1. Run `git status` and `git diff --stat` and `git diff` (include staged with `git diff --cached` if anything is staged).
2. If this is not a git work tree, stop.
3. Propose **one** message:

   - subject ≤ 72 chars, imperative, conventional prefix when it fits (`feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`)
   - optional body, wrapped, explaining why

Do not run `git commit`. Do not stage files. Print only the message.
