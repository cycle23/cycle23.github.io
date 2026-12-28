//go:build js && wasm

package main

import (
	"strconv"
	"syscall/js"
)

const (
	webReleaseKey      = "donkey_get_goat_got_release"
	webHighScoreKey    = "donkey_get_goat_got_high_score"
	webAchievementsKey = "donkey_get_goat_got_achievements"
)

func ensureWebReleaseSynced(ls js.Value) {
	cur := releaseIDFn()
	if cur == "" {
		return
	}
	v := ls.Call("getItem", webReleaseKey)
	if !v.IsNull() && !v.IsUndefined() && v.String() == cur {
		return
	}
	ls.Call("removeItem", webHighScoreKey)
	ls.Call("removeItem", webAchievementsKey)
	ls.Call("removeItem", "refactor_donkey_release")
	ls.Call("removeItem", "refactor_donkey_high_score")
	ls.Call("removeItem", "refactor_donkey_achievements")
	ls.Call("removeItem", "refactor_donkey_pr22_high_score")
	ls.Call("removeItem", "refactor_donkey_pr22_achievements")
	ls.Call("setItem", webReleaseKey, cur)
}

func loadHighScore() int {
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return 0
	}
	ensureWebReleaseSynced(ls)
	v := ls.Call("getItem", webHighScoreKey)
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
	ensureWebReleaseSynced(ls)
	ls.Call("setItem", webHighScoreKey, strconv.Itoa(score))
}

func loadAchievements() map[string]string {
	out := map[string]string{}
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return out
	}
	ensureWebReleaseSynced(ls)
	v := ls.Call("getItem", webAchievementsKey)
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
	ensureWebReleaseSynced(ls)
	ls.Call("setItem", webAchievementsKey, encodeAchievementList(m))
}
