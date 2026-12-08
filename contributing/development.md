# Development

## Bootstrap (host)

Check-only (no installs):

```sh
./.bootstrap/host-tool-check
```

Required host tools: `git`, `mise` (see `.bootstrap/host-tools.conf`).

## Install project tools

```sh
mise install
mise run preload
```

`preload` downloads Go module dependencies.
Go is pinned in `mise.toml`.

Module and build caches go under `.local/` (gitignored).

## Build and run

```sh
mise run build          # → .local/bin/plz
.local/bin/plz version
.local/bin/plz --help
.local/bin/plz list
.local/bin/plz hello
```

Standalone:

```sh
go build -o plz ./cmd/plz
```

## Check

```sh
mise run test
mise run check
mise run fmt
```

Goose is optional for development. Print-runtime plays and `--dry-run` do not
need it. `plz doctor` reports whether `goose` is on PATH.
