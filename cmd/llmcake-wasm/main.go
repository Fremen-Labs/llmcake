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

func jsMergeSync(_ js.Value, args []js.Value) any {
	strArg := func(i int) string {
		if i < len(args) && args[i].Type() == js.TypeString {
			return args[i].String()
		}
		return ""
	}
	return mergeSyncJSON(strArg(0), strArg(1))
}

func jsDecodeBundle(_ js.Value, args []js.Value) any {
	if len(args) < 1 || args[0].Type() != js.TypeString {
		return encodeResponse(bundleDecodeResponse{OK: false, Error: "missing bundle code"})
	}
	return decodeBundleJSON(args[0].String())
}

func jsEncodeBundle(_ js.Value, args []js.Value) any {
	if len(args) < 1 || args[0].Type() != js.TypeString {
		return encodeResponse(bundleEncodeResponse{OK: false, Error: "missing bundle JSON"})
	}
	compressed := len(args) > 1 && args[1].Type() == js.TypeBoolean && args[1].Bool()
	return encodeBundleJSON(args[0].String(), compressed)
}

func jsVersion(_ js.Value, _ []js.Value) any {
	return wasmVersion
}

func main() {
	api := js.Global().Get("Object").New()
	api.Set("evaluate", js.FuncOf(jsEvaluate))
	api.Set("catalog", js.FuncOf(jsCatalog))
	api.Set("mergeSync", js.FuncOf(jsMergeSync))
	api.Set("decodeBundle", js.FuncOf(jsDecodeBundle))
	api.Set("encodeBundle", js.FuncOf(jsEncodeBundle))
	api.Set("version", js.FuncOf(jsVersion))
	js.Global().Set("__llmcakeWasm", api)

	// Keep the Go WASM runtime alive for subsequent JS calls.
	select {}
}
