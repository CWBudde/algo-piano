// Package assets embeds the web piano's shipped physical presets and IRs.
package assets

import "embed"

//go:embed presets/fitted-c4-mayfly.json presets/modal-prior.json ir/default_96k.wav ir/body_48k.wav
var Web embed.FS
