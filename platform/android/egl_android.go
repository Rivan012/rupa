//go:build android && cgo

package android

/*
#cgo LDFLAGS: -lEGL -landroid

#include <EGL/egl.h>
#include <stdint.h>

static EGLSurface gofwCreateWindowSurface(EGLDisplay dpy, EGLConfig cfg, uintptr_t winPtr) {
	return eglCreateWindowSurface(dpy, cfg, (EGLNativeWindowType)winPtr, NULL);
}
*/
import "C"

import (
	"errors"
	"fmt"
)

type cgoEGLSurface struct {
	display C.EGLDisplay
	context C.EGLContext
	surface C.EGLSurface
	config  C.EGLConfig
	samples int
	vsync   bool
}

type eglSurface interface {
	Init(nativeWindow uintptr) error
	SwapBuffers()
	DestroySurfaceOnly()
	Destroy()
}

func newEGLSurface(samples int, vsync bool) eglSurface {
	return &cgoEGLSurface{
		display: C.EGL_NO_DISPLAY,
		context: C.EGL_NO_CONTEXT,
		surface: C.EGL_NO_SURFACE,
		samples: samples,
		vsync:   vsync,
	}
}

func (s *cgoEGLSurface) Init(nativeWindow uintptr) error {
	if nativeWindow == 0 {
		return errors.New("android/egl: null ANativeWindow")
	}

	if s.display == C.EGL_NO_DISPLAY {
		dpy := C.eglGetDisplay(C.EGL_DEFAULT_DISPLAY)
		if dpy == C.EGL_NO_DISPLAY {
			return errors.New("android/egl: eglGetDisplay failed")
		}
		if C.eglInitialize(dpy, nil, nil) == C.EGL_FALSE {
			return fmt.Errorf("android/egl: eglInitialize failed: 0x%x", int(C.eglGetError()))
		}

		attribs := []C.EGLint{
			C.EGL_RENDERABLE_TYPE, C.EGL_OPENGL_ES3_BIT,
			C.EGL_SURFACE_TYPE, C.EGL_WINDOW_BIT,
			C.EGL_RED_SIZE, 8,
			C.EGL_GREEN_SIZE, 8,
			C.EGL_BLUE_SIZE, 8,
			C.EGL_ALPHA_SIZE, 8,
			C.EGL_NONE,
		}
		var cfg C.EGLConfig
		var numCfg C.EGLint
		if C.eglChooseConfig(dpy, &attribs[0], &cfg, 1, &numCfg) == C.EGL_FALSE || numCfg < 1 {
			return errors.New("android/egl: no matching GLES3 EGLConfig")
		}

		ctxAttribs := []C.EGLint{
			C.EGL_CONTEXT_CLIENT_VERSION, 3,
			C.EGL_NONE,
		}
		ctx := C.eglCreateContext(dpy, cfg, C.EGL_NO_CONTEXT, &ctxAttribs[0])
		if ctx == C.EGL_NO_CONTEXT {
			return fmt.Errorf("android/egl: eglCreateContext failed: 0x%x", int(C.eglGetError()))
		}

		s.display = dpy
		s.config = cfg
		s.context = ctx
	}

	s.DestroySurfaceOnly()
	surf := C.gofwCreateWindowSurface(s.display, s.config, C.uintptr_t(nativeWindow))
	if surf == C.EGL_NO_SURFACE {
		return fmt.Errorf("android/egl: eglCreateWindowSurface failed: 0x%x", int(C.eglGetError()))
	}
	if C.eglMakeCurrent(s.display, surf, surf, s.context) == C.EGL_FALSE {
		C.eglDestroySurface(s.display, surf)
		return fmt.Errorf("android/egl: eglMakeCurrent failed: 0x%x", int(C.eglGetError()))
	}

	interval := C.EGLint(0)
	if s.vsync {
		interval = 1
	}
	C.eglSwapInterval(s.display, interval)
	s.surface = surf
	return nil
}

func (s *cgoEGLSurface) SwapBuffers() {
	if s.display != C.EGL_NO_DISPLAY && s.surface != C.EGL_NO_SURFACE {
		C.eglSwapBuffers(s.display, s.surface)
	}
}

func (s *cgoEGLSurface) DestroySurfaceOnly() {
	if s.display != C.EGL_NO_DISPLAY && s.surface != C.EGL_NO_SURFACE {
		C.eglMakeCurrent(s.display, C.EGL_NO_SURFACE, C.EGL_NO_SURFACE, C.EGL_NO_CONTEXT)
		C.eglDestroySurface(s.display, s.surface)
		s.surface = C.EGL_NO_SURFACE
	}
}

func (s *cgoEGLSurface) Destroy() {
	s.DestroySurfaceOnly()
	if s.display != C.EGL_NO_DISPLAY {
		if s.context != C.EGL_NO_CONTEXT {
			C.eglDestroyContext(s.display, s.context)
			s.context = C.EGL_NO_CONTEXT
		}
		C.eglTerminate(s.display)
		s.display = C.EGL_NO_DISPLAY
	}
}
