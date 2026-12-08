# Architecture

```text
CLI (flags, printers)
  → config (XDG TOML, env)
  → catalog (search path, first FQ wins)
  → play (parse PLAY.md, names, expand)
  → model (--model only; default is the ACP agent's own model)
  → launch (ACP stdio client)
```

## Layers

- `cmd/plz`: process entry, signals
- `internal/cli`: cobra (`plz run`, `list`, `show`, …)
- `internal/config`: host paths and `config.toml`
- `internal/catalog`: discovery and name resolve
- `internal/play`: format, names, expansion
- `internal/model`: model pick
- `internal/acp`: JSON-RPC 2.0 NDJSON ACP client
- `internal/launch`: expand prompt, spawn ACP agent
- `internal/api`: `--output json|yaml` resources
- `internal/envvars`: help SSOT
- `plays/`: builtin packages, `go:embed`

## Search path (high to low)

1. `--play-path` (repeatable)
2. `PLAZE__PLAY_PATH`
3. `config.toml` `[paths].play_path`
4. `.plaze/plays` walking up from cwd
5. `$XDG_DATA_HOME/plaze/plays`
6. `$XDG_CONFIG_HOME/plaze/plays`
7. Embedded `plays/` tree

Missing directories are skipped. A missing `config.toml` is defaults.

## Launch (ACP)

`plz run` starts an ACP agent over stdio. Default argv is `goose acp`
([goose ACP server](https://goose-docs.ai/docs/guides/goose-cli-commands)).
Any ACP agent can be configured in `acp.argv`.

Flow (ACP v1): `initialize` → `session/new` → `session/prompt`.
Assistant text arrives as `session/update` `agent_message_chunk` and is
written to stdout. Agent stderr (nono banners, Goose chrome) is discarded
unless `--verbose`.

`--print` writes the expanded prompt and does not start an agent.
`--dry-run` prints the plan.
