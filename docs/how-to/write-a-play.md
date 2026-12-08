# Write a play

1. Create a directory `<root>/<namespace>/<name>/`.
2. Add `PLAY.md` with front matter (see [play format](../reference/play-format.md)).
3. Put the directory on the search path:

```sh
plz --play-path ~/plays list
# or
export PLAZE__PLAY_PATH=~/plays
# or
mkdir -p .plaze/plays/salotz/my-play
```

4. Check it:

```sh
plz show salotz/my-play
plz salotz/my-play --dry-run
```

Namespace and name must be lowercase hyphenated tokens.
Declare at least one `role: fallback` model.
