# Run a play

```sh
plz <play> [args...]
plz run <play> [args...]
```

Names:

```sh
plz run spellcheck README.md
plz run salotz/spellcheck README.md
plz run salotz.spellcheck README.md
plz run plaze://salotz/spellcheck README.md
plz run 'spellcheck' README.md
```

Useful flags:

- `--dry-run` / `-n`: plan only
- `--print`: expanded prompt on stdout
- `--plain`: raw Markdown even on a TTY (good for editors that still run in a terminal)
- `--no-color`: glamour without color, or combine with `--plain`
- `--fallback`: skip preferred models
- `--model ID`: must be listed on the play
- `--verbose` / `-v`: ACP agent stderr and tool-call notices
- `--output json`: machine-readable `list` / `show` / dry-run

Stdout is a TTY: Markdown is rendered for the terminal, then a blank line.
Stdout is a file or pipe: raw Markdown, then a blank line (MarkText, `tee`, redirects).

Pipe stdin into `$STDIN`:

```sh
git diff | plz run --print explain-error
```
