//go:build android && cgo

package android

/*
#cgo LDFLAGS: -lEGL -landroid

#include <EGL/egl.h>
#include <android/native_window.h>
#include <stdint.h>

static void gofwSetBuffersGeometry(uintptr_t winPtr, EGLint format) {
	ANativeWindow_setBuffersGeometry((ANativeWindow*)winPtr, 0, 0, (int32_t)format);
}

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
	display    C.EGLDisplay
	context    C.EGLContext
	surface    C.EGLSurface
	config     C.EGLConfig
	samples    int
	vsync      bool
	contextGen uint64
}

type eglSurface interface {
	Init(nativeWindow uintptr) error
	SwapBuffers()
	DestroySurfaceOnly()
	Destroy()
	ContextGen() uint64
	IsSurfaceReady() bool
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

		attribsES3 := []C.EGLint{
			C.EGL_RENDERABLE_TYPE, C.EGL_OPENGL_ES3_BIT,
			C.EGL_SURFACE_TYPE, C.EGL_WINDOW_BIT,
			C.EGL_RED_SIZE, 8,
			C.EGL_GREEN_SIZE, 8,
			C.EGL_BLUE_SIZE, 8,
			C.EGL_ALPHA_SIZE, 8,
			C.EGL_NONE,
		}
		attribsES2 := []C.EGLint{
			C.EGL_RENDERABLE_TYPE, C.EGL_OPENGL_ES2_BIT,
			C.EGL_SURFACE_TYPE, C.EGL_WINDOW_BIT,
			C.EGL_RED_SIZE, 8,
			C.EGL_GREEN_SIZE, 8,
			C.EGL_BLUE_SIZE, 8,
			C.EGL_ALPHA_SIZE, 8,
			C.EGL_NONE,
		}
		var cfg C.EGLConfig
		var numCfg C.EGLint
		if C.eglChooseConfig(dpy, &attribsES3[0], &cfg, 1, &numCfg) == C.EGL_FALSE || numCfg < 1 {
			if C.eglChooseConfig(dpy, &attribsES2[0], &cfg, 1, &numCfg) == C.EGL_FALSE || numCfg < 1 {
				C.eglTerminate(dpy)
				return errors.New("android/egl: no matching GLES3/GLES2 EGLConfig")
			}
		}

		ctxAttribs := []C.EGLint{
			C.EGL_CONTEXT_CLIENT_VERSION, 3,
			C.EGL_NONE,
		}
		ctx := C.eglCreateContext(dpy, cfg, C.EGL_NO_CONTEXT, &ctxAttribs[0])
		if ctx == C.EGL_NO_CONTEXT {
			C.eglTerminate(dpy)
			return fmt.Errorf("android/egl: eglCreateContext failed: 0x%x", int(C.eglGetError()))
		}

		s.display = dpy
		s.config = cfg
		s.context = ctx
		s.contextGen++
	}

	s.DestroySurfaceOnly()
	var format C.EGLint
	if C.eglGetConfigAttrib(s.display, s.config, C.EGL_NATIVE_VISUAL_ID, &format) == C.EGL_TRUE && format != 0 {
		C.gofwSetBuffersGeometry(C.uintptr_t(nativeWindow), format)
	}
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
		if C.eglSwapBuffers(s.display, s.surface) == C.EGL_FALSE {
			if C.eglGetError() == C.EGL_CONTEXT_LOST {
				s.Destroy()
			}
		}
	}
}

func (s *cgoEGLSurface) ContextGen() uint64 {
	return s.contextGen
}

func (s *cgoEGLSurface) IsSurfaceReady() bool {
	return s.display != C.EGL_NO_DISPLAY && s.surface != C.EGL_NO_SURFACE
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
