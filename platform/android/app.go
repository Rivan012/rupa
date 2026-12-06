package android

import "sync"

// AppFunc is invoked on the OS-locked Android render thread once NativeActivity starts.
type AppFunc func(win *Window)

var (
	appMu        sync.RWMutex
	registeredFn AppFunc
)

// RegisterApp registers the entrypoint invoked by ANativeActivity_onCreate on Android.
func RegisterApp(fn AppFunc) {
	appMu.Lock()
	registeredFn = fn
	appMu.Unlock()
}

func getRegisteredApp() AppFunc {
	appMu.RLock()
	fn := registeredFn
	appMu.RUnlock()
	return fn
}
