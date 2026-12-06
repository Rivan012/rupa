package gles

import "github.com/USERNAME/gofw/render"

type FrameStats struct {
	DrawCalls int
	Vertices  int
	Indices   int
}

// Driver abstracts low-level OpenGL ES 3.0 state calls so batching and scissor math stay testable on any host.
type Driver interface {
	Init() error
	Viewport(width, height int)
	Clear(r, g, b, a float32)
	EnableScissor(x, y, width, height int)
	DisableScissor()
	UploadGeometry(vertices []render.Vertex2D, indices []uint32)
	DrawIndexed(tex render.ImageID, indexOffset, indexCount int)
	CreateTexture(width, height int, rgba []byte) (render.ImageID, error)
	DeleteTexture(id render.ImageID)
	Destroy()
}
