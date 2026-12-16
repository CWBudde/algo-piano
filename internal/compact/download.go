//go:build pianoweb && js

package compact

var webBanks = map[string]func() *bank{}

// InstallWebBank publishes only complete banks, leaving failed loads retryable.
func InstallWebBank(sound string, data []byte) error {
	b, err := decodeWebBank(sound, data)
	if err != nil {
		return err
	}
	webBanks[sound] = func() *bank { return b }
	return nil
}
