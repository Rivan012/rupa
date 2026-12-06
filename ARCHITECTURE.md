# Arsitektur

## Lapisan

```
examples/ (app)
   |
widget/   -> core/ (layout, event, geometry)
   |
render/   (interface Renderer) -> GLES impl
   |
platform/ (interface Window, Input) -> android/ | desktop/
```

## Interface inti (draft)

```go
type Window interface {
    Events() <-chan Event
    Size() (w, h int, dpi float32)
    SwapBuffers()
}

type Renderer interface {
    BeginFrame(w, h int)
    FillRect(r Rect, c Color)
    FillRoundRect(r Rect, radius float32, c Color)
    DrawImage(img ImageID, dst Rect)
    DrawText(run TextRun, at Point, c Color)
    PushClip(r Rect)
    PopClip()
    EndFrame()
}
```

## Model UI
Immediate-mode untuk v1: tiap frame, app memanggil fungsi widget yang menghitung layout dan menggambar.

## Threading
Satu goroutine UI. Semua panggilan JNI/GL dari thread yang sama (gunakan `runtime.LockOSThread`).

## Keputusan (ADR)
Catat tiap keputusan penting di `docs/adr/NNNN-judul.md`: konteks, keputusan, konsekuensi.
