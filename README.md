# plaze

Please do this.

`plz` is a launcher for **plays**: named, repeatable agent jobs you start from
the CLI the way you start a command.

```sh
plz run spellcheck README.md
plz run zypper-dup-digest
plz list
```

A play is not a skill and not a Goose recipe.

- Skill: instructions the *agent* loads mid-session
- Recipe: a Goose session shortcut, tied to one harness
- Play: a *human start* with a stable name, help, model policy, and a runtime

This repo is the format, the catalog, and the `plz` binary.
It is not a package manager. SAPM installs static content; plaze runs jobs.

FQ project name: `salotz.plaze`.

## Declarations

Per [RFC 014: Project declarations](https://github.com/salotz/rfcs/tree/master/rfcs/salotz.014_project-declarations)
(`salotz.014_project-declarations`):

| topic              | stance      |
|--------------------|-------------|
| lifecycle phase    | prototype   |
| maintenance intent | as-is       |
| authorship         | vibe-coded  |
| contributions      | closed      |
| support            | none        |

This project is experimental only.
It was produced entirely by conversational prompting in one session, with no prior spec and no systematic review.
Do not depend on the CLI, play format, or catalog.
Treat structure and edge behavior as suspect until proven.
APIs and storage may vanish; success is learning, not adoption.

## Quick start

```sh
sh .bootstrap/host-tool-check
mise install && mise run preload
mise run build
.local/bin/plz list
.local/bin/plz show spellcheck
.local/bin/plz run --dry-run spellcheck README.md
.local/bin/plz run hello
```

`plz run` starts an ACP agent (default: `goose acp`) and prints only the
agent reply. `--print` shows the prompt without launching. See `plz doctor`.

## Names

Canonical handle (SAPM owner/name): `namespace/name`

- Fully qualified: `salotz/spellcheck`
- URI: `plaze://salotz/spellcheck`
- Dotted alias: `salotz.spellcheck`
- Short name: `spellcheck` when it is unique in the catalog

Ambiguous short names error with the FQ candidates. Nothing is picked silently.

## Builtin plays

Shipped in the binary (override with files on the search path):

- `plaze/hello`: smoke test (print runtime)
- `plaze/self-test`: verification checklist (print runtime)
- `salotz/spellcheck`: copy-edit a file (small models preferred)
- `salotz/summarize`: summarize a file or stdin
- `salotz/summarize-log`: digest a log
- `salotz/explain-error`: explain a failure
- `salotz/commit-message`: propose a commit message (does not commit)
- `salotz/review`: review a path or the current diff
- `salotz/zypper-dup-digest`: read-only OS upgrade digest
- `salotz/grill-me`: interactive Socratic session
- `salotz/journal-capture`: messy notes to journal bullets

## Play packages

A play is a directory with `PLAY.md` (YAML front matter plus markdown body).
See [docs/reference/play-format.md](docs/reference/play-format.md) and
[plays/](plays/).

## Docs

- [docs/](docs/): operator docs
- [design/goals.md](design/goals.md): product intent
- [contributing/development.md](contributing/development.md): build and test
