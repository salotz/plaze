// Package plays embeds the shipped play collection in the plz binary.
package plays

import "embed"

// FS is the builtin play tree (PLAY.md files under namespace/name/).
//
//go:embed all:plaze all:salotz
var FS embed.FS
