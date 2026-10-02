package handlers

import (
	"fmt"
	"log/slog"
	"runtime/debug"
)

// PanicHandler recovers a panic in a goroutine and logs it. Use as `defer handlers.PanicHandler()`.
func PanicHandler() {
	if r := recover(); r != nil {
		err := fmt.Errorf("panic recovered: %v", r)
		slog.Error(err.Error(), "stack", string(debug.Stack()))
	}
}
