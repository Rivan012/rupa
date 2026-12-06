//go:build (android || gles) && cgo

package gles

/*
#cgo android LDFLAGS: -lGLESv3
#cgo !android LDFLAGS: -lGLESv2

#include <GLES3/gl3.h>
#include <stdlib.h>

static void gofwVertexAttribFloat(GLuint index, GLint size, GLsizei stride, size_t byteOffset) {
	glEnableVertexAttribArray(index);
	glVertexAttribPointer(index, size, GL_FLOAT, GL_FALSE, stride, (const void*)byteOffset);
}

static void gofwDrawElementsOffset(GLsizei count, size_t byteOffset) {
	glDrawElements(GL_TRIANGLES, count, GL_UNSIGNED_INT, (const void*)byteOffset);
}
*/
import "C"

import (
	"errors"
	"fmt"
	"unsafe"

	"github.com/Rivan012/rupa/render"
)

const vertexStrideBytes = 9 * 4

type cgoDriver struct {
	program     C.GLuint
	vao         C.GLuint
	vbo         C.GLuint
	ebo         C.GLuint
	uViewport   C.GLint
	uTexture    C.GLint
	scissorOn   bool
	vpW, vpH    int
}

func newDefaultDriver() Driver {
	return &cgoDriver{}
}

func (d *cgoDriver) Init() error {
	vs, err := compileGLShader(C.GL_VERTEX_SHADER, VertexShaderES300)
	if err != nil {
		return err
	}
	defer C.glDeleteShader(vs)

	fs, err := compileGLShader(C.GL_FRAGMENT_SHADER, FragmentShaderES300)
	if err != nil {
		return err
	}
	defer C.glDeleteShader(fs)

	prog := C.glCreateProgram()
	C.glAttachShader(prog, vs)
	C.glAttachShader(prog, fs)
	C.glLinkProgram(prog)

	var linked C.GLint
	C.glGetProgramiv(prog, C.GL_LINK_STATUS, &linked)
	if linked == C.GL_FALSE {
		logText := programInfoLog(prog)
		C.glDeleteProgram(prog)
		return fmt.Errorf("gles: link program failed: %s", logText)
	}
	d.program = prog

	cViewport := C.CString("uViewport")
	cTexture := C.CString("uTexture")
	d.uViewport = C.glGetUniformLocation(prog, cViewport)
	d.uTexture = C.glGetUniformLocation(prog, cTexture)
	C.free(unsafe.Pointer(cViewport))
	C.free(unsafe.Pointer(cTexture))

	C.glGenVertexArrays(1, &d.vao)
	C.glGenBuffers(1, &d.vbo)
	C.glGenBuffers(1, &d.ebo)

	C.glBindVertexArray(d.vao)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, d.vbo)
	C.glBindBuffer(C.GL_ELEMENT_ARRAY_BUFFER, d.ebo)

	C.gofwVertexAttribFloat(0, 2, vertexStrideBytes, 0)
	C.gofwVertexAttribFloat(1, 2, vertexStrideBytes, 8)
	C.gofwVertexAttribFloat(2, 4, vertexStrideBytes, 16)
	C.gofwVertexAttribFloat(3, 1, vertexStrideBytes, 32)

	C.glBindVertexArray(0)
	C.glDisable(C.GL_DEPTH_TEST)
	C.glEnable(C.GL_BLEND)
	C.glBlendFunc(C.GL_ONE, C.GL_ONE_MINUS_SRC_ALPHA)
	return nil
}

func (d *cgoDriver) Viewport(width, height int) {
	d.ViewportScaled(width, height, width, height)
}

func (d *cgoDriver) ViewportScaled(physW, physH, logicalW, logicalH int) {
	d.vpW = physW
	d.vpH = physH
	C.glViewport(0, 0, C.GLsizei(physW), C.GLsizei(physH))
	C.glUseProgram(d.program)
	C.glUniform2f(d.uViewport, C.GLfloat(logicalW), C.GLfloat(logicalH))
	C.glUniform1i(d.uTexture, 0)
}

func (d *cgoDriver) Clear(r, g, b, a float32) {
	if d.scissorOn {
		C.glDisable(C.GL_SCISSOR_TEST)
		d.scissorOn = false
	}
	C.glClearColor(C.GLfloat(r), C.GLfloat(g), C.GLfloat(b), C.GLfloat(a))
	C.glClear(C.GL_COLOR_BUFFER_BIT)
}

func (d *cgoDriver) EnableScissor(x, y, width, height int) {
	if !d.scissorOn {
		C.glEnable(C.GL_SCISSOR_TEST)
		d.scissorOn = true
	}
	C.glScissor(C.GLint(x), C.GLint(y), C.GLsizei(width), C.GLsizei(height))
}

func (d *cgoDriver) DisableScissor() {
	if d.scissorOn {
		C.glDisable(C.GL_SCISSOR_TEST)
		d.scissorOn = false
	}
}

func (d *cgoDriver) UploadGeometry(vertices []render.Vertex2D, indices []uint32) {
	if len(vertices) == 0 || len(indices) == 0 {
		return
	}
	C.glBindVertexArray(d.vao)
	C.glBindBuffer(C.GL_ARRAY_BUFFER, d.vbo)
	C.glBufferData(
		C.GL_ARRAY_BUFFER,
		C.GLsizeiptr(len(vertices)*vertexStrideBytes),
		unsafe.Pointer(&vertices[0]),
		C.GL_STREAM_DRAW,
	)
	C.glBindBuffer(C.GL_ELEMENT_ARRAY_BUFFER, d.ebo)
	C.glBufferData(
		C.GL_ELEMENT_ARRAY_BUFFER,
		C.GLsizeiptr(len(indices)*4),
		unsafe.Pointer(&indices[0]),
		C.GL_STREAM_DRAW,
	)
}

func (d *cgoDriver) DrawIndexed(tex render.ImageID, indexOffset, indexCount int) {
	if indexCount <= 0 {
		return
	}
	C.glUseProgram(d.program)
	C.glBindVertexArray(d.vao)
	if tex != render.InvalidImage {
		C.glActiveTexture(C.GL_TEXTURE0)
		C.glBindTexture(C.GL_TEXTURE_2D, C.GLuint(tex))
	}
	C.gofwDrawElementsOffset(C.GLsizei(indexCount), C.size_t(indexOffset*4))
}

func (d *cgoDriver) CreateTexture(width, height int, rgba []byte) (render.ImageID, error) {
	if width <= 0 || height <= 0 || len(rgba) < width*height*4 {
		return render.InvalidImage, errors.New("gles: invalid texture data")
	}
	var id C.GLuint
	C.glGenTextures(1, &id)
	C.glBindTexture(C.GL_TEXTURE_2D, id)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MIN_FILTER, C.GL_NEAREST)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_MAG_FILTER, C.GL_NEAREST)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_S, C.GL_CLAMP_TO_EDGE)
	C.glTexParameteri(C.GL_TEXTURE_2D, C.GL_TEXTURE_WRAP_T, C.GL_CLAMP_TO_EDGE)
	C.glPixelStorei(C.GL_UNPACK_ALIGNMENT, 1)
	C.glTexImage2D(
		C.GL_TEXTURE_2D,
		0,
		C.GL_RGBA8,
		C.GLsizei(width),
		C.GLsizei(height),
		0,
		C.GL_RGBA,
		C.GL_UNSIGNED_BYTE,
		unsafe.Pointer(&rgba[0]),
	)
	return render.ImageID(id), nil
}

func (d *cgoDriver) DeleteTexture(id render.ImageID) {
	if id == render.InvalidImage {
		return
	}
	tex := C.GLuint(id)
	C.glDeleteTextures(1, &tex)
}

func (d *cgoDriver) Destroy() {
	if d.ebo != 0 {
		C.glDeleteBuffers(1, &d.ebo)
		d.ebo = 0
	}
	if d.vbo != 0 {
		C.glDeleteBuffers(1, &d.vbo)
		d.vbo = 0
	}
	if d.vao != 0 {
		C.glDeleteVertexArrays(1, &d.vao)
		d.vao = 0
	}
	if d.program != 0 {
		C.glDeleteProgram(d.program)
		d.program = 0
	}
}

func compileGLShader(shaderType C.GLenum, source string) (C.GLuint, error) {
	sh := C.glCreateShader(shaderType)
	cSrc := C.CString(source)
	cLen := C.GLint(len(source))
	C.glShaderSource(sh, 1, &cSrc, &cLen)
	C.free(unsafe.Pointer(cSrc))
	C.glCompileShader(sh)

	var compiled C.GLint
	C.glGetShaderiv(sh, C.GL_COMPILE_STATUS, &compiled)
	if compiled == C.GL_FALSE {
		var logLen C.GLint
		C.glGetShaderiv(sh, C.GL_INFO_LOG_LENGTH, &logLen)
		msg := "unknown shader error"
		if logLen > 1 {
			buf := make([]byte, int(logLen))
			C.glGetShaderInfoLog(sh, logLen, nil, (*C.GLchar)(unsafe.Pointer(&buf[0])))
			msg = string(buf[:len(buf)-1])
		}
		C.glDeleteShader(sh)
		return 0, fmt.Errorf("gles: compile shader failed: %s", msg)
	}
	return sh, nil
}

func programInfoLog(prog C.GLuint) string {
	var logLen C.GLint
	C.glGetProgramiv(prog, C.GL_INFO_LOG_LENGTH, &logLen)
	if logLen <= 1 {
		return "unknown link error"
	}
	buf := make([]byte, int(logLen))
	C.glGetProgramInfoLog(prog, logLen, nil, (*C.GLchar)(unsafe.Pointer(&buf[0])))
	return string(buf[:len(buf)-1])
}
