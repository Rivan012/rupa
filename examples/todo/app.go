package main

import (
	"fmt"
	"strings"

	"github.com/USERNAME/gofw/core/geometry"
	"github.com/USERNAME/gofw/core/layout"
	"github.com/USERNAME/gofw/widget"
)

type FilterMode uint8

const (
	FilterAll FilterMode = iota
	FilterActive
	FilterDone
)

type TodoItem struct {
	ID    int
	Title string
	Done  bool
}

type TodoApp struct {
	Root *widget.Root

	items      []TodoItem
	nextID     int
	filter     FilterMode
	darkMode   bool
	filteredIx []int

	inputField  *widget.TextField
	statusLabel *widget.Label
	themeBtn    *widget.Button
	btnAll      *widget.Button
	btnActive   *widget.Button
	btnDone     *widget.Button
	listView    *widget.List
}

func NewTodoApp() *TodoApp {
	app := &TodoApp{
		nextID: 4,
		items: []TodoItem{
			{ID: 1, Title: "Siapkan pipeline GLES 3.0", Done: true},
			{ID: 2, Title: "Uji constraint layout Row & Column", Done: true},
			{ID: 3, Title: "Integrasi input sentuh Android", Done: false},
		},
	}
	app.buildUI()
	app.refreshList()
	return app
}

func (a *TodoApp) buildUI() {
	headerTitle := widget.NewTitleLabel("Daftar Tugas")
	a.themeBtn = widget.NewButton("Gelap", func() {
		a.darkMode = !a.darkMode
		if a.darkMode {
			a.Root.Theme = widget.DarkTheme()
			a.themeBtn.Text = "Terang"
		} else {
			a.Root.Theme = widget.DefaultTheme()
			a.themeBtn.Text = "Gelap"
		}
	})
	a.themeBtn.Variant = widget.ButtonSecondary

	headerRow := widget.NewRow(8,
		widget.Expand(headerTitle, 1),
		widget.Fixed(a.themeBtn),
	)

	a.inputField = widget.NewTextField("Tambah tugas baru...")
	a.inputField.OnSubmit = func(_ string) {
		a.AddCurrentInput()
	}
	addBtn := widget.NewButton("Tambah", func() {
		a.AddCurrentInput()
	})

	inputRow := widget.NewRow(8,
		widget.Expand(a.inputField, 1),
		widget.Fixed(addBtn),
	)

	a.btnAll = widget.NewButton("Semua", func() { a.SetFilter(FilterAll) })
	a.btnActive = widget.NewButton("Aktif", func() { a.SetFilter(FilterActive) })
	a.btnDone = widget.NewButton("Selesai", func() { a.SetFilter(FilterDone) })
	filterRow := widget.NewRow(8,
		widget.Expand(a.btnAll, 1),
		widget.Expand(a.btnActive, 1),
		widget.Expand(a.btnDone, 1),
	)

	a.statusLabel = widget.NewLabel("")
	a.statusLabel.Muted = true

	emptyLabel := widget.NewLabel("Tidak ada tugas pada tampilan ini.")
	emptyLabel.Muted = true

	a.listView = widget.NewList(0, 60, a.buildTodoRow)
	a.listView.Spacing = 8
	a.listView.Empty = widget.NewCenter(emptyLabel)

	mainCol := widget.NewColumn(12,
		widget.Fixed(headerRow),
		widget.Fixed(inputRow),
		widget.Fixed(filterRow),
		widget.Fixed(a.statusLabel),
		widget.Expand(a.listView, 1),
	)
	mainCol.CrossAxisAlignment = layout.CrossAxisStretch

	a.Root = widget.NewRoot(widget.NewPadding(geometry.InsetsAll(16), mainCol))
}

func (a *TodoApp) AddCurrentInput() {
	trimmed := strings.TrimSpace(a.inputField.Value)
	if trimmed == "" {
		return
	}
	a.items = append(a.items, TodoItem{
		ID:    a.nextID,
		Title: trimmed,
		Done:  false,
	})
	a.nextID++
	a.inputField.SetValue("")
	a.refreshList()
}

func (a *TodoApp) SetFilter(mode FilterMode) {
	a.filter = mode
	a.listView.ScrollOffset = 0
	a.refreshList()
}

func (a *TodoApp) ToggleAt(itemIdx int) {
	if itemIdx < 0 || itemIdx >= len(a.items) {
		return
	}
	a.items[itemIdx].Done = !a.items[itemIdx].Done
	a.refreshList()
}

func (a *TodoApp) DeleteAt(itemIdx int) {
	if itemIdx < 0 || itemIdx >= len(a.items) {
		return
	}
	a.items = append(a.items[:itemIdx], a.items[itemIdx+1:]...)
	a.refreshList()
}

func (a *TodoApp) refreshList() {
	a.filteredIx = a.filteredIx[:0]
	remaining := 0
	for i, it := range a.items {
		if !it.Done {
			remaining++
		}
		switch a.filter {
		case FilterActive:
			if it.Done {
				continue
			}
		case FilterDone:
			if !it.Done {
				continue
			}
		}
		a.filteredIx = append(a.filteredIx, i)
	}

	a.btnAll.Variant = variantForFilter(a.filter == FilterAll)
	a.btnActive.Variant = variantForFilter(a.filter == FilterActive)
	a.btnDone.Variant = variantForFilter(a.filter == FilterDone)

	a.statusLabel.Text = fmt.Sprintf("%d belum selesai dari %d tugas", remaining, len(a.items))
	a.listView.ItemCount = len(a.filteredIx)
}

func (a *TodoApp) buildTodoRow(visibleIdx int) widget.Widget {
	if visibleIdx < 0 || visibleIdx >= len(a.filteredIx) {
		return nil
	}
	realIdx := a.filteredIx[visibleIdx]
	item := a.items[realIdx]

	stateLabel := "[ ]"
	if item.Done {
		stateLabel = "[x]"
	}
	toggleBtn := widget.NewButton(stateLabel, func() {
		a.ToggleAt(realIdx)
	})
	toggleBtn.Variant = widget.ButtonGhost

	title := widget.NewLabel(item.Title)
	title.SingleLine = true
	title.Muted = item.Done

	delBtn := widget.NewButton("Hapus", func() {
		a.DeleteAt(realIdx)
	})
	delBtn.Variant = widget.ButtonDanger

	row := widget.NewRow(8,
		widget.Fixed(toggleBtn),
		widget.Expand(title, 1),
		widget.Fixed(delBtn),
	)
	return widget.NewCard(geometry.InsetsSymmetric(10, 6), row)
}

func variantForFilter(active bool) widget.ButtonVariant {
	if active {
		return widget.ButtonPrimary
	}
	return widget.ButtonSecondary
}
