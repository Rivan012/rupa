package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
)

func runInit(args []string) int {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	modulePath := fs.String("module", "", "Go module path for the new app")
	appID := fs.String("app-id", "dev.gofw.app", "Android application ID")

	ordered := reorderFlags(args, map[string]bool{})
	if err := fs.Parse(ordered); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "penggunaan: rupa init <nama-folder> [--module=example.com/myapp] [--app-id=dev.gofw.app]")
		return 2
	}

	targetDir := fs.Arg(0)
	appName := filepath.Base(targetDir)
	mod := *modulePath
	if mod == "" {
		mod = "example.com/" + appName
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "gagal membuat folder %s: %v\n", targetDir, err)
		return 1
	}

	goModContent := fmt.Sprintf("module %s\n\ngo 1.22\n\nrequire github.com/Rivan012/rupa v0.0.0\n", mod)
	envContent := fmt.Sprintf("APP_ID=%s\nAPP_NAME=%s\nDEV_BACKEND=desktop\nANDROID_ABIS=arm64-v8a,x86_64\n", *appID, appName)
	mainGoContent := `package main

import (
	"fmt"

	"github.com/Rivan012/rupa/core/geometry"
	"github.com/Rivan012/rupa/platform"
	"github.com/Rivan012/rupa/platform/desktop"
	"github.com/Rivan012/rupa/render/gles"
	"github.com/Rivan012/rupa/widget"
)

func main() {
	win, err := desktop.NewWindow(platform.DefaultWindowConfig("gofw App"))
	if err != nil {
		panic(err)
	}
	defer win.Close()

	renderer, err := gles.NewRenderer()
	if err != nil {
		panic(err)
	}
	defer renderer.Destroy()

	count := 0
	label := widget.NewTitleLabel("Klik: 0")
	btn := widget.NewButton("Tambah", func() {
		count++
		label.Text = fmt.Sprintf("Klik: %d", count)
	})

	col := widget.NewColumn(12, widget.Fixed(label), widget.Fixed(btn))
	root := widget.NewRoot(widget.NewPadding(geometry.InsetsAll(24), col))

	for !win.ShouldClose() {
		win.PollEvents()
	drain:
		for {
			select {
			case ev := <-win.Events():
				root.DispatchEvent(ev)
			default:
				break drain
			}
		}

		w, h, _ := win.Size()
		root.Layout(float64(w), float64(h))
		renderer.BeginFrame(w, h)
		root.Paint(renderer)
		renderer.EndFrame()
		win.SwapBuffers()
	}
}
`

	files := map[string]string{
		filepath.Join(targetDir, "go.mod"):  goModContent,
		filepath.Join(targetDir, ".env"):    envContent,
		filepath.Join(targetDir, "main.go"): mainGoContent,
	}
	for path, body := range files {
		if _, err := os.Stat(path); err == nil {
			fmt.Fprintf(os.Stderr, "dilewati (sudah ada): %s\n", path)
			continue
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "gagal menulis %s: %v\n", path, err)
			return 1
		}
	}

	fmt.Printf("Proyek %s berhasil diinisialisasi di %s\n", appName, targetDir)
	return 0
}
