# 003. Play package format

## Status

Accepted

## Context

Skills use `SKILL.md`. Goose recipes use YAML. The launcher needs a package
that is not a package *manager*, with help, models, and a body.

## Decision

A play package is a directory containing `PLAY.md`:

- YAML front matter: identity, description, models, runtime, mode, arguments,
  examples, optional Goose knobs
- Markdown body: instructions, with `$ARGUMENTS` / `$1` substitution

`apiVersion: plaze/v1alpha1`, `kind: Play`.

This is not SAPM. A later SAPM adapter may install these trees into
`~/.local/share/plaze/plays`.

## Consequences

One file is enough to start. Extra assets in the directory are allowed and
ignored by v1 except as context the agent can read if the body says so.
