# Goals

## One-liner

Named agent jobs you start like a command: `plz spellcheck`.

## Main goal

Give the operator a **front door** for repeatable agent work.

Today the choices are an ad-hoc prompt (`goose "…"`), an in-session slash
command, or a harness-specific recipe file. None of those is a catalog of
jobs with stable names, help, and model policy that Emacs, a desktop palette,
and the shell can share.

A **play** is that job. **plaze** is the catalog format. **`plz`** is the
first frontend.

## Name

- Project / repo: **plaze**
- Binary: **plz** (please)
- FQ PRJX name: `salotz.plaze`
- Config: `~/.config/plaze`
- Env: `PLAZE__…`
- Play URI: `plaze://namespace/name`

## Principles

- Catalog is the stable object. Frontends consume it.
- Invocation, not a second copy of a skill body. A play *may* wrap a skill
  later; v1 inlines the body in `PLAY.md`.
- Human start is a PATH command. Slash menus stay inside harnesses.
- Always declare models, including a fallback.
- Fully qualified names are canonical. Short names are a shortcut when unique.
- Not an orchestrator. One play, one session or one-shot.
- Not a package manager. SAPM can install play trees later.

## MVP

1. `plz <play>` launches Goose (or prints, for print-runtime plays).
2. `PLAY.md` packages with help, models, fallback, FQ names.
3. A shipped collection that includes `hello` (no Goose) and
   `zypper-dup-digest` (the motivating job).
4. `list`, `show`, `which`, `doctor`, `--dry-run`, `--print`.

## Non-goals

- Replacing Agent Skills or Goose recipes
- Session herding, ACP ownership, multi-agent fleets
- A new prompt language
- A GUI (CLI is enough to prove the noun)
- SAPM / fetch / lock / install
- Requiring Goose for every play (print runtime exists so the tool is dogfoodable)
