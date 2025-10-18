package embeddedrules

import (
	"embed"
)

//go:embed all:ruleset
var FS embed.FS
