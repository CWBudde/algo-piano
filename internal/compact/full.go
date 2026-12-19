package compact

import "fmt"

// NativeBank shares the measured layers while keeping per-instance state private.
type NativeBank struct {
	sound string
	first int
	rows  [][3]voice
}

// DecodeNative combines web keys with the outer 52 keys for acoustic pianos.
// A nil middle uses the already cached embedded web fit.
func DecodeNative(sound string, middleData, outerData []byte) (*NativeBank, error) {
	var middle *bank
	if load := webBanks[sound]; middleData == nil && load != nil {
		middle = load()
	} else {
		var err error
		middle, err = decodeWebBank(sound, middleData)
		if err != nil {
			return nil, err
		}
	}
	if sound == "rhodes" {
		return extendKeyboard(sound, middle), nil
	}
	outer, err := decodeForPlayback(outerData, sound)
	if err != nil {
		return nil, err
	}
	rows := make([][3]voice, 88)
	for i := range rows {
		n := 21 + i
		if n >= MinNote && n <= MaxNote {
			rows[i] = middle[n-MinNote]
			continue
		}
		row, ok := outer[n]
		if !ok {
			return nil, fmt.Errorf("missing native Compact key %d for %s", n, sound)
		}
		rows[i] = row
	}
	return &NativeBank{sound, 21, rows}, nil
}

func (b *NativeBank) New(rate int) *Engine {
	e := newEngine(rate, b.first, b.first+len(b.rows)-1)
	e.useBank(b.sound, b.rows)
	return e
}

// DecodeKeyboard loads one C3–B5 CPB1 bank without the acoustic outer keys.
func DecodeKeyboard(sound string, data []byte) (*NativeBank, error) {
	rows, err := decodeWebBank(sound, data)
	if err != nil {
		return nil, err
	}
	return extendKeyboard(sound, rows), nil
}

// Keep each source voice's Note so Engine.tune transposes its partials.
// The fitted envelopes and residuals remain shared and immutable.
func extendKeyboard(sound string, middle *bank) *NativeBank {
	rows := make([][3]voice, 88)
	for i := range rows {
		rows[i] = middle[max(MinNote, min(21+i, MaxNote))-MinNote]
	}
	return &NativeBank{sound, 21, rows}
}
