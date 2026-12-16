// Package scripts bundles the study inputs used by the offline pianolab command.
package scripts

import "embed"

// Lab contains only the full keyboard score and the measured instrument banks.
//
//go:embed kawai-dwg/listen/prelude.txt struck-study/*.json.gz
var Lab embed.FS
