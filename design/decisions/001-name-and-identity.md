# 001. Name and identity

## Status

Accepted

## Context

The operator idea called these jobs "plays" (football). The launcher needed a
project name and a short command that is pleasant to type all day.

## Decision

- Project: **plaze**
- Binary: **plz**
- FQ PRJX name: `salotz.plaze`
- Play URIs: `plaze://namespace/name`

`plz spellcheck` reads as "please spellcheck".

## Consequences

The word "play" stays overloaded (Ansible, theatre, sports). Inside this repo
it is the job noun. The binary name avoids `play` on PATH.
