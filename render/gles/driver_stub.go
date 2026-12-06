//go:build !((android || gles) && cgo)

package gles

import "github.com/USERNAME/gofw/render"

type stubScissor struct {
	Enabled    bool
	X, Y, W, H int
}

type stubDriver struct {
	nextTex  render.ImageID
	textures map[render.ImageID]struct{}
	Scissor  stubScissor
	Draws    int
}

func newDefaultDriver() Driver {
	return &stubDriver{
		textures: make(map[render.ImageID]struct{}),
	}
}

func (d *stubDriver) Init() error {
	if d.textures == nil {
		d.textures = make(map[render.ImageID]struct{})
	}
	return nil
}

func (d *stubDriver) Viewport(width, height int) {}

func (d *stubDriver) Clear(r, g, b, a float32) {
	d.Scissor.Enabled = false
}

func (d *stubDriver) EnableScissor(x, y, width, height int) {
	d.Scissor = stubScissor{Enabled: true, X: x, Y: y, W: width, H: height}
}

func (d *stubDriver) DisableScissor() {
	d.Scissor.Enabled = false
}

func (d *stubDriver) UploadGeometry(vertices []render.Vertex2D, indices []uint32) {}

func (d *stubDriver) DrawIndexed(tex render.ImageID, indexOffset, indexCount int) {
	if indexCount > 0 {
		d.Draws++
	}
}

func (d *stubDriver) CreateTexture(width, height int, rgba []byte) (render.ImageID, error) {
	d.nextTex++
	id := d.nextTex
	d.textures[id] = struct{}{}
	return id, nil
}

func (d *stubDriver) DeleteTexture(id render.ImageID) {
	delete(d.textures, id)
}

func (d *stubDriver) Destroy() {
	clear(d.textures)
}
