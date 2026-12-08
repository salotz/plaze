# Play format

File: `PLAY.md` at the root of a play package directory.

```markdown
---
apiVersion: plaze/v1alpha1
kind: Play
namespace: salotz
name: spellcheck
title: Spellcheck a document
description: One-line help used by plz list.
keywords: [writing]
version: 0.1.0
runtime: acp            # ACP agent (default)
mode: one-shot          # one-shot | interactive
timeout: 180            # seconds, 0 means none
models:
  - id: gpt-4.1-mini
    provider: openai
    role: preferred
  - id: default
    provider: goose
    role: fallback
arguments:
  - name: path
    description: File to check
    required: true
examples:
  - command: plz spellcheck README.md
    description: Check a file
goose:
  builtins: [developer]
---

Markdown body. Substitutions: `$ARGUMENTS`, `$1`…`$9`, `$CWD`, `$PLAY`, `$STDIN`.
```

Required: `namespace`, `name`, `description`, `models` with at least one
fallback, non-empty body.

`apiVersion` defaults to `plaze/v1alpha1`. `runtime` defaults to `goose`.
`mode` defaults to `one-shot`.
