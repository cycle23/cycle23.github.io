//go:build js && wasm

package main

func initDebugLog()                           {}
func closeDebugLog()                          {}
func debugLog(string, string, ...any)         {}
func logPanicIfAny(string)                    {}
