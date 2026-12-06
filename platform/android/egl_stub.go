//go:build !(android && cgo)

package android

type eglSurface interface {
	Init(nativeWindow uintptr) error
	SwapBuffers()
	DestroySurfaceOnly()
	Destroy()
}

type stubEGLSurface struct{}

func newEGLSurface(samples int, vsync bool) eglSurface {
	return &stubEGLSurface{}
}

func (s *stubEGLSurface) Init(nativeWindow uintptr) error { return nil }
func (s *stubEGLSurface) SwapBuffers()                    {}
func (s *stubEGLSurface) DestroySurfaceOnly()             {}
func (s *stubEGLSurface) Destroy()                        {}
