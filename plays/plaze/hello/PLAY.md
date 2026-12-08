---
apiVersion: plaze/v1alpha1
kind: Play
namespace: plaze
name: hello
title: Hello
description: One-shot smoke test. The agent replies with a short hello. Uses the host ACP agent (Goose by default).
keywords:
  - smoke
version: 0.1.0
runtime: acp
mode: one-shot
timeout: 60
models:
  - id: default
    provider: agent
    role: fallback
examples:
  - command: plz run hello
    description: Ask the agent to say hello
  - command: plz run plaze/hello --print
    description: Show the prompt without launching
---

Reply in one or two short sentences.

Confirm you are running as an agent for play $PLAY.
Mention the working directory $CWD.
Do not use tools. Do not ask a question.
