# Concepts

A **play** is a human-started job. You type a name; plaze loads the package,
picks a model, and starts a runtime.

A **skill** is agent-loaded. Goose may still load skills during a play if the
body says so. The launcher does not replace that.

Launch is ACP: `plz run` starts an ACP agent (default `goose acp`) and
prints the assistant text. It does not generate Goose recipes.

The **catalog** is the list of plays. Frontends (this CLI, later Emacs or a
palette) should consume the catalog rather than each inventing a format.
