# 006. Runtimes

## Status

Accepted (supersedes Goose-recipe runtime)

## Context

The first cut spawned `goose run --recipe` and inherited Goose/nono stdout.
That tied plaze to one harness and dumped sandbox banners into the operator's
terminal. The operator asked for ACP as the backend, Goose as one ACP server.

## Decision

v1 launch is **ACP over stdio**. Default agent: `goose acp`.

`--print` dumps the expanded prompt without an agent.
`--dry-run` prints the plan.
`--verbose` shows agent stderr and tool-call notices.

Plays do not select a model by default. Preferred models on the play are
advisory and `--model` choices. Auto-applying `openai:gpt-4.1-mini` 401s on
hosts that use another provider.

## Consequences

Emacs and a desktop palette can call the same `plz` binary later.
Swap the ACP argv to use a different agent without changing play packages.
