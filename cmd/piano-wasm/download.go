//go:build pianoweb && js

package main

import (
	"errors"
	"syscall/js"

	"github.com/cwbudde/algo-piano/internal/compact"
	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/internal/physicalfit"
)

var modalRhodes *measured.Bank

func loadRhodes() (*measured.Bank, error) {
	if modalRhodes == nil {
		return nil, errors.New("Rhodes bank unavailable")
	}
	return modalRhodes, nil
}

func registerBankLoader() {
	js.Global().Set("wasmLoadBank", js.FuncOf(wasmLoadBank))
}

func wasmLoadBank(_ js.Value, args []js.Value) any {
	if len(args) != 3 || !args[2].InstanceOf(js.Global().Get("Uint8Array")) {
		return false
	}
	model, sound := args[0].String(), args[1].String()
	switch sound {
	case "rhodes-mk2":
		if model != "modal" {
			return false
		}
	case "wurlitzer":
		if model != "modal" && model != "compact" {
			return false
		}
	case "steinway", "salamander", "yamaha-c3", "kawai-grand", "meta-upright", "rhodes":
	default:
		return false
	}
	data := make([]byte, args[2].Length())
	js.CopyBytesToGo(data, args[2])
	var err error
	switch {
	case model == "compact":
		err = compact.InstallWebBank(sound, data)
	case sound == "wurlitzer":
		var bank *measured.WurlitzerBank
		bank, err = measured.DecodeWurlitzer(data)
		if err == nil {
			modalWurlitzer = bank
		}
	case model == "modal" && (sound == "rhodes" || sound == "rhodes-mk2"):
		var bank *measured.Bank
		bank, err = measured.DecodeBank(data)
		if err == nil {
			if sound == "rhodes-mk2" {
				modalMkII = bank
			} else {
				modalRhodes = bank
			}
		}
	case model == "modal" || model == "dwg":
		err = physicalfit.InstallWebBank(model, sound, data)
	default:
		return false
	}
	if err != nil {
		println("cannot load", model, sound, err.Error())
		return false
	}
	return true
}
