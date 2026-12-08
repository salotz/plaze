# 005. Model selection

## Status

Accepted

## Context

Small jobs (spellcheck) should prefer cheap models. Every play still needs a
way to run when that model is not configured.

## Decision

Every play lists `models` with `id`, `provider`, and `role`.
At least one `role: fallback` is required.
Zero or more `role: preferred` come first.

Selection:

1. `--model ID` (must be on the play) or `--model fallback`
2. Else `--fallback` → first fallback
3. Else first preferred, or first fallback if none

Goose is given `GOOSE_MODEL` / recipe `settings.goose_model`.
plaze does not probe provider APIs in v1.

## Consequences

If Goose lacks the preferred model, the operator reruns with `--fallback`.
`plz doctor` does not validate remote model availability.
