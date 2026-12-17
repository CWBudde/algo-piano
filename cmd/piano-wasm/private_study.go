//go:build js && wasm && pianoweb && pianostudy

package main

import "syscall/js"

// Only the local study server supplies the experimental Wurlitzer DWG bank.
func init() {
	js.Global().Set("pianoStudyWurlitzer", true)
}
