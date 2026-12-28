//go:build !js || !wasm

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"
)

var (
	dbgMu    sync.Mutex
	dbgFile  *os.File
	dbgStart time.Time
)

func initDebugLog() {
	dbgMu.Lock()
	defer dbgMu.Unlock()
	if dbgFile != nil {
		return
	}
	path := "donkey-debug.log"
	if exe, err := os.Executable(); err == nil {
		path = filepath.Join(filepath.Dir(exe), "donkey-debug.log")
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		f, err = os.OpenFile("donkey-debug.log", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
		if err != nil {
			return
		}
	}
	dbgFile = f
	dbgStart = time.Now()
	fmt.Fprintf(dbgFile, "=== Donkey Get Goat Got | release=%s | started=%s ===\n",
		buildRelease, dbgStart.Format(time.RFC3339))
}

func closeDebugLog() {
	dbgMu.Lock()
	defer dbgMu.Unlock()
	if dbgFile != nil {
		fmt.Fprintf(dbgFile, "[+%7.2fs] [SESSION ] closing\n", time.Since(dbgStart).Seconds())
		_ = dbgFile.Sync()
		_ = dbgFile.Close()
		dbgFile = nil
	}
}

func debugLog(cat, format string, args ...any) {
	dbgMu.Lock()
	defer dbgMu.Unlock()
	if dbgFile == nil {
		return
	}
	msg := fmt.Sprintf(format, args...)
	fmt.Fprintf(dbgFile, "[+%7.2fs] [%-8s] %s\n", time.Since(dbgStart).Seconds(), cat, msg)
}

func logPanicIfAny(where string) {
	r := recover()
	if r == nil {
		return
	}
	dbgMu.Lock()
	if dbgFile != nil {
		fmt.Fprintf(dbgFile, "[+%7.2fs] [PANIC   ] in %s: %v\n%s\n",
			time.Since(dbgStart).Seconds(), where, r, string(debug.Stack()))
		_ = dbgFile.Sync()
		_ = dbgFile.Close()
		dbgFile = nil
	}
	dbgMu.Unlock()
	panic(r)
}
