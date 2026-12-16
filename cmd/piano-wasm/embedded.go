//go:build js && wasm && !pianoweb

package main

import (
	"sync"

	"github.com/cwbudde/algo-piano/internal/measured"
	"github.com/cwbudde/algo-piano/scripts"
)

func registerBankLoader() {}

var loadRhodes = sync.OnceValues(func() (*measured.Bank, error) { return measured.DecodeBank(scripts.Rhodes) })
