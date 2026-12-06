package gles

import (
	"testing"

	"github.com/Rivan012/rupa/core/color"
	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/render"
)

type spyDriver struct {
	stubDriver
	scissors [][4]int
}

func (s *spyDriver) EnableScissor(x, y, w, h int) {
	s.stubDriver.EnableScissor(x, y, w, h)
	s.scissors = append(s.scissors, [4]int{x, y, w, h})
}

func TestBatchCoalescingAndClipFlip(t *testing.T) {
	spy := &spyDriver{}
	r, err := NewRendererWithDriver(spy)
	if err != nil {
		t.Fatalf("NewRendererWithDriver failed: %v", err)
	}
	defer r.Destroy()

	r.BeginFrame(400, 300)
	r.FillRect(geometry.RectFromLTWH(10, 10, 50, 50), color.Red)
	r.FillRect(geometry.RectFromLTWH(70, 10, 50, 50), color.Blue)

	r.PushClip(geometry.RectFromLTWH(0, 20, 200, 100))
	r.PushClip(geometry.RectFromLTWH(30, 50, 200, 100))
	r.FillRect(geometry.RectFromLTWH(40, 60, 40, 40), color.Green)
	r.PopClip()
	r.PopClip()

	r.DrawText(render.TextRun{Text: "OK", Font: render.DefaultFont(16)}, geometry.Pt(10, 150), color.White)
	r.EndFrame()

	stats := r.LastFrameStats()
	if stats.DrawCalls != 3 {
		t.Fatalf("expected 3 coalesced batches (unclipped quads, clipped quad, text), got %d", stats.DrawCalls)
	}
	if len(spy.scissors) != 1 {
		t.Fatalf("expected 1 scissor activation, got %d", len(spy.scissors))
	}
	// Intersected clip is (30, 50)-(200, 120) -> width 170, height 70, GL bottom Y = 300 - 120 = 180.
	wantScissor := [4]int{30, 180, 170, 70}
	if spy.scissors[0] != wantScissor {
		t.Fatalf("got GL scissor %v, want %v", spy.scissors[0], wantScissor)
	}
}
