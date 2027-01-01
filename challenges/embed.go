package challenges

import "embed"

// FS holds the bundled challenge JSON files.
//
//go:embed go/*.json
var FS embed.FS
