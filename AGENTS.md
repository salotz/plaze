# Agent guidelines

This project follows the guidelines at https://github.com/salotz/agent-guidelines
(local checkout often `~/tree/personal/devel/agent-guidelines`).

- Read `content/shared/generic-agent-guidelines.md` (or equivalent) for agent-assisted work.
- Prefer task-specific tools over shell.
- Follow salotz RFC 22 (project layout), RFC 23/24 (host context), RFC 28 (PRJX).
- Cache remote resources locally when possible.
- Use compacted inlining for referenced standards.
- Check `content/shared/summaries/` before fetching full external standards.

See agent-guidelines `content/shared/glossary.md` for term definitions.

## This repository

FQ name `salotz.plaze`.
Go CLI shipped as a standalone binary named `plz`.

Play launcher: a catalog of named agent jobs and a front door that starts them.
Not a package manager (that is SAPM). Not a session orchestrator.

### Pointers

- [README.md](./README.md): human hub
- [docs/](./docs/): operator docs
- [`.appinfo/meta.toml`](./.appinfo/meta.toml): application info + env registry
- [design/goals.md](./design/goals.md): product goals
- [design/decisions/](./design/decisions/): ADRs
- [plays/](./plays/): builtin play packages (also embedded in the binary)
- [contributing/development.md](./contributing/development.md): bootstrap → build → test
- [`examples/`](./examples/): portable config sample
- `.prjx-root`, [`.config/`](./.config/): PRJX root + portable metadata
- `mise.toml`, `.editorconfig`, `.bootstrap/`: tooling

### Tooling entrypoints

```sh
sh .bootstrap/host-tool-check
mise install && mise run preload
mise run build
mise run test
mise run check
```

Prefer `mise run` / `mise exec` so pins and `.local` Go caches apply.

### Implementation notes for agents

- Language: Go. Module path: `github.com/salotz/plaze`.
- Binary entrypoint: `cmd/plz`.
- Keep packages small under `internal/…`.
- Play format: `PLAY.md` with YAML front matter. Parser in `internal/play`.
- Catalog discovery: `internal/catalog`. First root wins on FQ collision.
- Names: `namespace/name`, `plaze://namespace/name`, `namespace.name`, unique short name.
- Config TOML under `$XDG_CONFIG_HOME/plaze` with `PLAZE__…` overrides.
  ACP agent argv: `acp.argv` / `PLAZE__ACP_ARGV` (default `goose acp`).
- Launch: `plz run <play>`. Do not treat a bare play name as a command.
- Env registry: `internal/envvars` plus `.appinfo/meta.toml`. Keep them aligned.
- Builtin plays live in `plays/` and are `go:embed`ed. Edit the files, not a second copy.
- Do not add stub commands.
- Do not invent a package manager here.
