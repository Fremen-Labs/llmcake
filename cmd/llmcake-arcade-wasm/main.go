//go:build js && wasm

package main

import "syscall/js"

func strArg(args []js.Value, i int) string {
	if i < len(args) && args[i].Type() == js.TypeString {
		return args[i].String()
	}
	return ""
}

func boolArg(args []js.Value, i int) bool {
	return i < len(args) && args[i].Type() == js.TypeBoolean && args[i].Bool()
}

func intArg(args []js.Value, i int) int {
	if i < len(args) && args[i].Type() == js.TypeNumber {
		return args[i].Int()
	}
	return 0
}

func main() {
	initArcade()
	api := js.Global().Get("Object").New()
	api.Set("importState", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeImportStateJSON(strArg(args, 0))
	}))
	api.Set("exportState", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		return arcadeExportStateJSON()
	}))
	api.Set("list", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeListJSON(strArg(args, 0), boolArg(args, 1))
	}))
	api.Set("unlock", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeUnlockJSON(strArg(args, 0), strArg(args, 1))
	}))
	api.Set("startSession", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeStartSessionJSON(strArg(args, 0), strArg(args, 1), strArg(args, 2), strArg(args, 3))
	}))
	api.Set("getSession", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeGetSessionJSON(strArg(args, 0), strArg(args, 1), strArg(args, 2))
	}))
	api.Set("action", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeActionJSON(strArg(args, 0), strArg(args, 1), strArg(args, 2), strArg(args, 3))
	}))
	api.Set("leaderboard", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeLeaderboardJSON(strArg(args, 0))
	}))
	api.Set("expand", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeExpandJSON(strArg(args, 0), strArg(args, 1), strArg(args, 2))
	}))
	api.Set("awards", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		return arcadeAwardsJSON()
	}))
	api.Set("daily", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeDailyJSON(strArg(args, 0))
	}))
	api.Set("floorNotes", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeFloorNotesJSON(intArg(args, 0))
	}))
	api.Set("addFloorNote", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeAddFloorNoteJSON(strArg(args, 0))
	}))
	api.Set("autoDelve", js.FuncOf(func(_ js.Value, args []js.Value) any {
		return arcadeAutoDelveJSON(strArg(args, 0), strArg(args, 1), strArg(args, 2))
	}))
	api.Set("version", js.FuncOf(func(_ js.Value, _ []js.Value) any {
		return "llmcake-arcade-wasm-v1"
	}))
	js.Global().Set("__llmcakeArcade", api)
	select {}
}
