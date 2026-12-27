//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"
)

func loadHighScore() int {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return 0
	}
	v := ls.Call("getItem", "refactor_donkey_pr22_high_score")
	if v.IsNull() || v.IsUndefined() {
		return 0
	}
	n, err := strconv.Atoi(v.String())
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func saveHighScore(score int) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return
	}
	ls.Call("setItem", "refactor_donkey_pr22_high_score", strconv.Itoa(score))
}

func loadAchievements() map[string]string {
	out := map[string]string{}
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return out
	}
	v := ls.Call("getItem", "refactor_donkey_pr22_achievements")
	if v.IsNull() || v.IsUndefined() {
		return out
	}
	return parseAchievementList(v.String())
}

func saveAchievements(m map[string]string) {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return
	}
	ls.Call("setItem", "refactor_donkey_pr22_achievements", encodeAchievementList(m))
}
