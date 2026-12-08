# 002. Go standalone binary

## Status

Accepted

## Context

The requirement is a single compiled executable. This host already ships Go
CLIs (yerk) with mise-pinned toolchains.

## Decision

Implement `plz` in Go as `cmd/plz`, module `github.com/salotz/plaze`.
Embed the builtin play collection with `go:embed`.

## Consequences

Operators do not need a language runtime to run `plz`.
Play *packages* stay plaintext (`PLAY.md`) so SAPM can install them later
without compiling.
