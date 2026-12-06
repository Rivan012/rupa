//go:build !(android && cgo)

package android

import (
	"fmt"
	"os"
)

func LogInfo(format string, args ...any) {
	fmt.Printf("[rupa] "+format+"\n", args...)
}

func LogError(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "[rupa ERROR] "+format+"\n", args...)
}
