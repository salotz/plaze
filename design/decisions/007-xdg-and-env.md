# 007. XDG and env

## Status

Accepted

## Context

CLI application patterns: config under XDG, `APP__` env (RFC 027), missing
config means defaults.

## Decision

- Config dir: `$PLAZE__CONFIG_DIR` or `$XDG_CONFIG_HOME/plaze`
- Config file: `$PLAZE__CONFIG` or `<dir>/config.toml`
- User plays: `<config>/plays` and `$XDG_DATA_HOME/plaze/plays`
- Env prefix: `PLAZE__`

No telemetry. Agent-generated Goose transcripts stay in Goose's own state
dirs, not under plaze.

## Consequences

The repo does not ship an operator catalog. Examples live in `examples/`.
