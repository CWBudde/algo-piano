//go:build pianoweb && js

package physicalfit

import "bytes"

var banks = bankSet{}

// InstallWebBank uses the same range and validation as the embedded web fits.
func InstallWebBank(model, sound string, data []byte) error {
	b, err := decode(bytes.NewReader(data), model, model+"-"+sound, 48, 83)
	if err != nil {
		return err
	}
	banks[instrument{model, sound}] = func() (notes, error) { return b, nil }
	return nil
}
