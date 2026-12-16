//go:build pianofiles

package compact

// Native file-backed voices are constructed directly from decoded rows.
var webBanks map[string]func() *bank
