# 004. Naming

## Status

Accepted

## Context

SAPM naming notes: split owner and package; hyphenated tokens; owner/name as
the default handle; short names are nicknames; do not silently resolve
ambiguity. Yerk uses the same shape for `yerk://domain/name`.

## Decision

- Namespace and name: `^[a-z0-9]+(?:-[a-z0-9]+)*$`
- Canonical FQ: `namespace/name`
- URI: `plaze://namespace/name`
- Dotted alias: `namespace.name` (one dot; shell-friendly)
- Short name: `name` when unique in the catalog
- Quotes around a name are stripped (`plz 'spellcheck'`)

Unknown names suggest FQ candidates. Ambiguous shorts list the FQ options
and refuse to pick.

## Consequences

DNS-shaped owners (`example.com/foo`) are not v1. Revisit if SAPM play packs
need forge owners.
