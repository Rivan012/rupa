//go:build android && cgo

package android

/*
#cgo LDFLAGS: -landroid -llog

#include "native_activity_android.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"runtime"
	"time"
	"unicode"
	"unsafe"

	"github.com/Rivan012/rupa/core/event"
	"github.com/Rivan012/rupa/platform"
)

func LogInfo(format string, args ...any) {
	writeAndroidLog(C.ANDROID_LOG_INFO, fmt.Sprintf(format, args...))
}

func LogError(format string, args ...any) {
	writeAndroidLog(C.ANDROID_LOG_ERROR, fmt.Sprintf(format, args...))
}

func writeAndroidLog(prio C.int, msg string) {
	cMsg := C.CString(msg)
	C.rupaLog(prio, cMsg)
	C.free(unsafe.Pointer(cMsg))
}

//export ANativeActivity_onCreate
func ANativeActivity_onCreate(activity *C.ANativeActivity, savedState unsafe.Pointer, savedStateSize C.size_t) {
	LogInfo("ANativeActivity_onCreate")
	bridge := C.rupaBridgeCreate(activity)
	if bridge == nil {
		LogError("rupaBridgeCreate returned nil")
		return
	}
	startNativeActivity(bridge)
}

func startNativeActivity(bridge *C.RupaBridge) {
	C.rupaBridgeMarkRunning(bridge)

	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		looper := C.ALooper_prepare(C.ALOOPER_PREPARE_ALLOW_NON_CALLBACKS)
		if looper == nil {
			LogError("ALooper_prepare returned nil")
			C.rupaBridgeMarkDestroyed(bridge)
			return
		}
		C.ALooper_addFd(looper, C.int(bridge.msgread), C.RUPA_LOOPER_ID_CMD, C.ALOOPER_EVENT_INPUT, nil, nil)

		win := NewWindow(platform.DefaultWindowConfig("Rupa"))
		win.mu.Lock()
		win.poller = func() {
			pollNativeEvents(bridge, looper, win)
		}
		win.keyboardFn = func(show bool) {
			if show {
				C.rupaBridgeShowSoftInput(bridge, 1)
			} else {
				C.rupaBridgeShowSoftInput(bridge, 0)
			}
		}
		win.mu.Unlock()

		defer func() {
			_ = win.Close()
			C.rupaBridgeDetachInput(bridge)
			C.ALooper_removeFd(looper, C.int(bridge.msgread))
			C.rupaBridgeMarkDestroyed(bridge)
			LogInfo("native activity loop exited")
		}()

		fn := getRegisteredApp()
		if fn == nil {
			LogError("no app registered via android.RegisterApp; waiting for destroy")
			for !win.ShouldClose() {
				pollNativeEvents(bridge, looper, win)
			}
			return
		}
		fn(win)
	}()
}

func pollNativeEvents(bridge *C.RupaBridge, looper *C.ALooper, win *Window) {
	timeoutMs := C.int(0)
	if !win.HasSurface() || !win.IsActive() {
		timeoutMs = -1
	}

	var events C.int
	for !win.ShouldClose() {
		ident := C.ALooper_pollOnce(timeoutMs, nil, &events, nil)
		timeoutMs = 0
		if ident < 0 {
			break
		}

		switch ident {
		case C.RUPA_LOOPER_ID_CMD:
			handleNativeCommand(bridge, looper, win)
		case C.RUPA_LOOPER_ID_INPUT:
			handleNativeInput(bridge, win)
		}
	}
}

func handleNativeCommand(bridge *C.RupaBridge, looper *C.ALooper, win *Window) {
	cmd := C.rupaBridgeReadCmd(bridge)
	now := time.Now().UnixNano()

	switch cmd {
	case C.RUPA_CMD_INPUT_CHANGED:
		C.rupaBridgeApplyInputChanged(bridge, looper)

	case C.RUPA_CMD_INIT_WINDOW:
		nw := C.rupaBridgeApplyInitWindow(bridge)
		if nw == nil {
			return
		}
		w := int(C.ANativeWindow_getWidth(nw))
		h := int(C.ANativeWindow_getHeight(nw))
		dpi := float32(C.rupaBridgeDensityDpi(bridge)) / 160.0
		if dpi <= 0 {
			dpi = 1.0
		}
		LogInfo("INIT_WINDOW %dx%d dpi=%.2f", w, h, dpi)
		if err := win.OnSurfaceCreated(uintptr(unsafe.Pointer(nw)), w, h, dpi); err != nil {
			LogError("OnSurfaceCreated failed: %v", err)
		}

	case C.RUPA_CMD_TERM_WINDOW:
		LogInfo("TERM_WINDOW")
		win.OnSurfaceDestroyed()
		C.rupaBridgeAckTermWindow(bridge)

	case C.RUPA_CMD_WINDOW_RESIZED, C.RUPA_CMD_CONFIG_CHANGED:
		if bridge.window != nil {
			w := int(C.ANativeWindow_getWidth(bridge.window))
			h := int(C.ANativeWindow_getHeight(bridge.window))
			dpi := float32(C.rupaBridgeDensityDpi(bridge)) / 160.0
			if dpi <= 0 {
				dpi = 1.0
			}
			win.OnSurfaceChanged(w, h, dpi)
		}

	case C.RUPA_CMD_START:
		win.OnLifecycle(event.LifecycleStarted, now)

	case C.RUPA_CMD_RESUME:
		win.SetActive(true)
		win.OnLifecycle(event.LifecycleResumed, now)

	case C.RUPA_CMD_PAUSE:
		win.SetActive(false)
		win.OnLifecycle(event.LifecyclePaused, now)

	case C.RUPA_CMD_STOP:
		win.SetActive(false)
		win.OnLifecycle(event.LifecycleStopped, now)

	case C.RUPA_CMD_LOW_MEMORY:
		win.OnLifecycle(event.LifecycleLowMemory, now)

	case C.RUPA_CMD_DESTROY:
		LogInfo("CMD_DESTROY")
		win.SetActive(false)
		win.OnLifecycle(event.LifecycleDestroyed, now)
	}
}

func handleNativeInput(bridge *C.RupaBridge, win *Window) {
	q := bridge.inputQueue
	if q == nil {
		return
	}
	var ev *C.AInputEvent
	for C.AInputQueue_getEvent(q, &ev) >= 0 {
		if C.AInputQueue_preDispatchEvent(q, ev) != 0 {
			continue
		}
		handled := C.int(0)
		switch C.AInputEvent_getType(ev) {
		case C.AINPUT_EVENT_TYPE_MOTION:
			dispatchMotionEvent(win, ev)
			handled = 1
		case C.AINPUT_EVENT_TYPE_KEY:
			if dispatchKeyEvent(win, ev) {
				handled = 1
			}
		}
		C.AInputQueue_finishEvent(q, ev, handled)
	}
}

func dispatchMotionEvent(win *Window, ev *C.AInputEvent) {
	_, _, dpi := win.Size()
	if dpi <= 0 {
		dpi = 1.0
	}
	scale := float64(dpi)
	ts := int64(C.AMotionEvent_getEventTime(ev))

	rawAction := int(C.AMotionEvent_getAction(ev))
	action := rawAction & C.AMOTION_EVENT_ACTION_MASK
	pointerIdx := (rawAction & C.AMOTION_EVENT_ACTION_POINTER_INDEX_MASK) >> C.AMOTION_EVENT_ACTION_POINTER_INDEX_SHIFT

	switch action {
	case C.AMOTION_EVENT_ACTION_DOWN, C.AMOTION_EVENT_ACTION_POINTER_DOWN:
		if action == C.AMOTION_EVENT_ACTION_DOWN {
			pointerIdx = 0
		}
		pid := int64(C.AMotionEvent_getPointerId(ev, C.size_t(pointerIdx)))
		x := float64(C.AMotionEvent_getX(ev, C.size_t(pointerIdx))) / scale
		y := float64(C.AMotionEvent_getY(ev, C.size_t(pointerIdx))) / scale
		pressure := float64(C.AMotionEvent_getPressure(ev, C.size_t(pointerIdx)))
		win.OnTouch(TouchDown, pid, x, y, pressure, ts)

	case C.AMOTION_EVENT_ACTION_UP, C.AMOTION_EVENT_ACTION_POINTER_UP:
		if action == C.AMOTION_EVENT_ACTION_UP {
			pointerIdx = 0
		}
		pid := int64(C.AMotionEvent_getPointerId(ev, C.size_t(pointerIdx)))
		x := float64(C.AMotionEvent_getX(ev, C.size_t(pointerIdx))) / scale
		y := float64(C.AMotionEvent_getY(ev, C.size_t(pointerIdx))) / scale
		pressure := float64(C.AMotionEvent_getPressure(ev, C.size_t(pointerIdx)))
		win.OnTouch(TouchUp, pid, x, y, pressure, ts)

	case C.AMOTION_EVENT_ACTION_MOVE:
		count := int(C.AMotionEvent_getPointerCount(ev))
		for i := 0; i < count; i++ {
			pid := int64(C.AMotionEvent_getPointerId(ev, C.size_t(i)))
			x := float64(C.AMotionEvent_getX(ev, C.size_t(i))) / scale
			y := float64(C.AMotionEvent_getY(ev, C.size_t(i))) / scale
			pressure := float64(C.AMotionEvent_getPressure(ev, C.size_t(i)))
			win.OnTouch(TouchMove, pid, x, y, pressure, ts)
		}

	case C.AMOTION_EVENT_ACTION_CANCEL:
		count := int(C.AMotionEvent_getPointerCount(ev))
		for i := 0; i < count; i++ {
			pid := int64(C.AMotionEvent_getPointerId(ev, C.size_t(i)))
			x := float64(C.AMotionEvent_getX(ev, C.size_t(i))) / scale
			y := float64(C.AMotionEvent_getY(ev, C.size_t(i))) / scale
			win.OnTouch(TouchCancel, pid, x, y, 0, ts)
		}

	case C.AMOTION_EVENT_ACTION_SCROLL:
		pid := int64(C.AMotionEvent_getPointerId(ev, 0))
		x := float64(C.AMotionEvent_getX(ev, 0)) / scale
		y := float64(C.AMotionEvent_getY(ev, 0)) / scale
		hscroll := float64(C.AMotionEvent_getAxisValue(ev, C.AMOTION_EVENT_AXIS_HSCROLL, 0))
		vscroll := -float64(C.AMotionEvent_getAxisValue(ev, C.AMOTION_EVENT_AXIS_VSCROLL, 0))
		win.OnScroll(pid, x, y, hscroll, vscroll, ts)
	}
}

func dispatchKeyEvent(win *Window, ev *C.AInputEvent) bool {
	keyCode := C.AKeyEvent_getKeyCode(ev)
	switch keyCode {
	case C.AKEYCODE_BACK, C.AKEYCODE_VOLUME_UP, C.AKEYCODE_VOLUME_DOWN, C.AKEYCODE_VOLUME_MUTE:
		return false
	}

	action := C.AKeyEvent_getAction(ev)
	if action != C.AKEY_EVENT_ACTION_DOWN && action != C.AKEY_EVENT_ACTION_UP {
		return false
	}
	down := action == C.AKEY_EVENT_ACTION_DOWN
	meta := int(C.AKeyEvent_getMetaState(ev))
	mods := mapAndroidMeta(meta)
	code, ch := mapAndroidKey(keyCode, mods.Has(event.ModShift))
	ts := int64(C.AKeyEvent_getEventTime(ev))

	win.OnKey(down, code, ch, mods, ts)
	if down && ch != 0 && !mods.Has(event.ModCtrl) && !mods.Has(event.ModAlt) {
		win.OnTextInput(string(ch), ts)
	}
	return code != event.KeyUnknown || ch != 0
}

func mapAndroidMeta(meta int) event.Modifiers {
	var mods event.Modifiers
	if meta&C.AMETA_SHIFT_ON != 0 {
		mods |= event.ModShift
	}
	if meta&C.AMETA_CTRL_ON != 0 {
		mods |= event.ModCtrl
	}
	if meta&C.AMETA_ALT_ON != 0 {
		mods |= event.ModAlt
	}
	if meta&C.AMETA_META_ON != 0 {
		mods |= event.ModMeta
	}
	if meta&C.AMETA_CAPS_LOCK_ON != 0 {
		mods |= event.ModCapsLock
	}
	if meta&C.AMETA_NUM_LOCK_ON != 0 {
		mods |= event.ModNumLock
	}
	return mods
}

func mapAndroidKey(kc C.int32_t, shift bool) (event.KeyCode, rune) {
	if kc >= C.AKEYCODE_A && kc <= C.AKEYCODE_Z {
		idx := int(kc - C.AKEYCODE_A)
		ch := rune('a' + idx)
		if shift {
			ch = unicode.ToUpper(ch)
		}
		return event.KeyA + event.KeyCode(idx), ch
	}
	if kc >= C.AKEYCODE_0 && kc <= C.AKEYCODE_9 {
		idx := int(kc - C.AKEYCODE_0)
		shifted := ")!@#$%^&*("
		ch := rune('0' + idx)
		if shift {
			ch = rune(shifted[idx])
		}
		return event.Key0 + event.KeyCode(idx), ch
	}

	switch kc {
	case C.AKEYCODE_ENTER, C.AKEYCODE_NUMPAD_ENTER:
		return event.KeyEnter, 0
	case C.AKEYCODE_ESCAPE:
		return event.KeyEscape, 0
	case C.AKEYCODE_DEL:
		return event.KeyBackspace, 0
	case C.AKEYCODE_FORWARD_DEL:
		return event.KeyDelete, 0
	case C.AKEYCODE_TAB:
		return event.KeyTab, 0
	case C.AKEYCODE_SPACE:
		return event.KeySpace, ' '
	case C.AKEYCODE_MOVE_HOME:
		return event.KeyHome, 0
	case C.AKEYCODE_MOVE_END:
		return event.KeyEnd, 0
	case C.AKEYCODE_PAGE_UP:
		return event.KeyPageUp, 0
	case C.AKEYCODE_PAGE_DOWN:
		return event.KeyPageDown, 0
	case C.AKEYCODE_DPAD_LEFT:
		return event.KeyArrowLeft, 0
	case C.AKEYCODE_DPAD_RIGHT:
		return event.KeyArrowRight, 0
	case C.AKEYCODE_DPAD_UP:
		return event.KeyArrowUp, 0
	case C.AKEYCODE_DPAD_DOWN:
		return event.KeyArrowDown, 0
	case C.AKEYCODE_MINUS:
		return event.KeyUnknown, pickShift(shift, '-', '_')
	case C.AKEYCODE_EQUALS:
		return event.KeyUnknown, pickShift(shift, '=', '+')
	case C.AKEYCODE_LEFT_BRACKET:
		return event.KeyUnknown, pickShift(shift, '[', '{')
	case C.AKEYCODE_RIGHT_BRACKET:
		return event.KeyUnknown, pickShift(shift, ']', '}')
	case C.AKEYCODE_BACKSLASH:
		return event.KeyUnknown, pickShift(shift, '\\', '|')
	case C.AKEYCODE_SEMICOLON:
		return event.KeyUnknown, pickShift(shift, ';', ':')
	case C.AKEYCODE_APOSTROPHE:
		return event.KeyUnknown, pickShift(shift, '\'', '"')
	case C.AKEYCODE_COMMA:
		return event.KeyUnknown, pickShift(shift, ',', '<')
	case C.AKEYCODE_PERIOD:
		return event.KeyUnknown, pickShift(shift, '.', '>')
	case C.AKEYCODE_SLASH:
		return event.KeyUnknown, pickShift(shift, '/', '?')
	case C.AKEYCODE_GRAVE:
		return event.KeyUnknown, pickShift(shift, '`', '~')
	case C.AKEYCODE_AT:
		return event.KeyUnknown, '@'
	case C.AKEYCODE_PLUS:
		return event.KeyUnknown, '+'
	case C.AKEYCODE_STAR:
		return event.KeyUnknown, '*'
	case C.AKEYCODE_POUND:
		return event.KeyUnknown, '#'
	default:
		return event.KeyUnknown, 0
	}
}

func pickShift(shift bool, normal, shifted rune) rune {
	if shift {
		return shifted
	}
	return normal
}
