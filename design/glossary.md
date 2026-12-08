# Glossary

Format: [salotz RFC 29](https://github.com/salotz/rfcs/blob/master/rfcs/salotz.029_glossary-format.md).

## catalog

The merged set of [plays](#play) discovered from the search path.
First root wins when two packages share an [FQ name](#fq-name).

## fallback model

A [model](#model-policy) every play must declare.
Used when the operator passes `--fallback`, when no preferred model is listed,
or when they select it by id.

## fq name

Canonical play handle: `namespace/name` (SAPM owner/name family).
See also [play URI](#play-uri) and the dotted alias `namespace.name`.

## model policy

The list of acceptable models on a play: zero or more `preferred`, at least
one `fallback`.

## play

A named, repeatable, human-started agent job.
Package on disk is a directory containing [PLAY.md](#playmd).

## playmd

`PLAY.md`: YAML front matter plus markdown body. The play package format.

## plaze

This project. Catalog format plus the `plz` launcher.

## plz

The CLI binary. Reads as "please".

## runtime

How a play executes. v1: `goose` (start Goose with a generated recipe) or
`print` (write the expanded prompt to stdout).

## short name

The play `name` token without namespace.
Legal on the CLI only when exactly one catalog entry has that name.

## skill

Agent-loaded instructions (Agent Skills / `SKILL.md`).
Not a play. A play may wrap a skill later; it does not replace one.
