//go:build !(android && cgo)

package android

type eglSurface interface {
	Init(nativeWindow uintptr) error
	SwapBuffers()
	DestroySurfaceOnly()
	Destroy()
	ContextGen() uint64
	IsSurfaceReady() bool
}

type stubEGLSurface struct{}

func newEGLSurface(samples int, vsync bool) eglSurface {
	return &stubEGLSurface{}
}

func (s *stubEGLSurface) Init(nativeWindow uintptr) error { return nil }
func (s *stubEGLSurface) SwapBuffers()                    {}
func (s *stubEGLSurface) DestroySurfaceOnly()             {}
func (s *stubEGLSurface) Destroy()                        {}
func (s *stubEGLSurface) ContextGen() uint64              { return 0 }
func (s *stubEGLSurface) IsSurfaceReady() bool            { return false }
