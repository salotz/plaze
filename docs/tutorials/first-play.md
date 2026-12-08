# First play

Build `plz`, then run a play that does not need Goose:

```sh
mise run build
.local/bin/plz list
.local/bin/plz show spellcheck
.local/bin/plz run --print hello
```

Dry-run without starting a session:

```sh
.local/bin/plz run --dry-run spellcheck README.md
```

If an ACP agent is configured (default `goose acp`):

```sh
.local/bin/plz doctor
.local/bin/plz run hello
```
