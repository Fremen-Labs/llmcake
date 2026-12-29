//go:build js && wasm

package main

import "syscall/js"

func jsEvaluate(_ js.Value, args []js.Value) any {
	strArg := func(i int) string {
		if i < len(args) && args[i].Type() == js.TypeString {
			return args[i].String()
		}
		return ""
	}
	intArg := func(i int) int64 {
		if i < len(args) && args[i].Type() == js.TypeNumber {
			return int64(args[i].Float())
		}
		return 0
	}

	text := strArg(0)
	botID := strArg(1)
	botName := strArg(2)
	historyJSON := strArg(3)
	nowMs := intArg(4)
	installHex := strArg(5)

	return evaluateJSON(text, botID, botName, historyJSON, nowMs, installHex)
}

func jsCatalog(_ js.Value, _ []js.Value) any {
	return catalogJSON()
}

func jsVersion(_ js.Value, _ []js.Value) any {
	return wasmVersion
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("evaluate", js.FuncOf(jsEvaluate))
	api.Set("catalog", js.FuncOf(jsCatalog))
	api.Set("version", js.FuncOf(jsVersion))
	js.Global().Set("__llmcakeWasm", api)

	// Keep the Go WASM runtime alive for subsequent JS calls.
	select {}
}
