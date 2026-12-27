package main

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"corecontrol/configuration"
	"corecontrol/powermanager"
)

// Tipografía: Segoe UI de Windows; si no está, la de Fyne.
func winFont(name string) fyne.Resource {
	data, err := os.ReadFile(filepath.Join(os.Getenv("WINDIR"), "Fonts", name))
	if err != nil {
		return nil
	}
	return fyne.NewStaticResource(name, data)
}

var regular, bold = winFont("segoeui.ttf"), winFont("seguisb.ttf")

func (t coreTheme) Font(s fyne.TextStyle) fyne.Resource {
	if !s.Monospace && !s.Italic && !s.Symbol {
		if s.Bold && bold != nil {
			return bold
		}
		if !s.Bold && regular != nil {
			return regular
		}
	}
	return t.Theme.Font(s)
}

func svg(name, body string) fyne.Resource {
	return fyne.NewStaticResource(name+".svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24">`+body+`</svg>`))
}

var (
	iconPanel    = theme.NewThemedResource(svg("panel", `<path d="M3 3h8v10H3zM13 3h8v6h-8zM13 11h8v10h-8zM3 15h8v6H3z"/>`))
	iconPlans    = theme.NewThemedResource(svg("plans", `<path d="M13 2 4 14h6l-1 8 10-13h-6z"/>`))
	iconSettings = theme.NewThemedResource(svg("settings", `<path d="M3 5h9v2H3zM18 5h3v2h-3zM13 3h4v6h-4zM3 11h3v2H3zM12 11h9v2h-9zM7 9h4v6H7zM3 17h11v2H3zM20 17h1v2h-1zM15 15h4v6h-4z"/>`))
	appIcon      = svg("app", `<circle cx="12" cy="12" r="9" fill="#171E29" stroke="#F07A1A" stroke-width="4"/><circle cx="12" cy="12" r="3" fill="#FFFFFF"/>`)
)

// switcher es un interruptor de encendido y apagado.
type switcher struct {
	widget.BaseWidget
	on    *bool
	track *canvas.Rectangle
	knob  *canvas.Circle
	after []func()
}

func newSwitch(label string, on *bool, after ...func()) fyne.CanvasObject {
	s := &switcher{after: after, on: on, track: canvas.NewRectangle(border), knob: canvas.NewCircle(color.White)}
	s.track.CornerRadius = 11
	s.track.SetMinSize(fyne.NewSize(40, 22))
	s.track.Resize(fyne.NewSize(40, 22))
	s.knob.Resize(fyne.NewSize(16, 16))
	s.ExtendBaseWidget(s)
	s.paint()
	return container.NewHBox(container.NewCenter(s), widget.NewLabel(label))
}

func (s *switcher) paint() {
	x, fill := float32(3), border
	if *s.on {
		x, fill = 21, accent
	}
	s.knob.Move(fyne.NewPos(x, 3))
	s.track.FillColor = fill
	s.track.Refresh()
}

func (s *switcher) Tapped(*fyne.PointEvent) {
	*s.on = !*s.on
	s.paint()
	for _, f := range s.after {
		f()
	}
}

func (s *switcher) Cursor() desktop.Cursor { return desktop.PointerCursor }

func (s *switcher) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewWithoutLayout(s.track, s.knob))
}

// axis ubica las ocho etiquetas (100 a 30 °C) junto a sus líneas.
type axis struct{}

func (axis) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(44, 230) }

func (axis) Layout(o []fyne.CanvasObject, s fyne.Size) {
	for i, t := range o {
		t.Move(fyne.NewPos(0, float32(i)*(s.Height-14)/7))
		t.Resize(fyne.NewSize(40, 14))
	}
}

// historyChart dibuja CPU (naranja) y GPU (verde) sobre una cuadrícula tenue.
func historyChart(cpu, gpu *gauge, cfg *configuration.Config) fyne.CanvasObject {
	var r *canvas.Raster
	r = canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		if w < 2 || h < 20 || r.Size().Height == 0 {
			return color.Transparent
		}
		pad := 7 * float64(h) / float64(r.Size().Height)
		at := func(v float64) float64 {
			return pad + (100-math.Max(30, math.Min(100, v)))/70*(float64(h)-2*pad)
		}
		var out color.NRGBA
		for k := 0; k <= 7; k++ {
			if y == int(at(float64(30+10*k))) {
				out = color.NRGBA{255, 255, 255, 22}
			}
		}
		for k := 0; k <= 6; k++ {
			if x == k*(w-1)/6 && float64(y) >= math.Floor(at(100)) && float64(y) <= at(30) {
				out = color.NRGBA{255, 255, 255, 22}
			}
		}
		step := 149 / float64(w-1)
		for i, g := range []*gauge{cpu, gpu} {
			// 150 muestras ocupan el ancho; la última queda a la derecha.
			pos := float64(x)*step - float64(150-len(g.history))
			c := []color.NRGBA{accent, teal}[i]
			out = over(areaPixel(g.history, pos, step, float64(y), at(30), at, c), out)
		}
		return out
	})
	cpu.chart, gpu.chart = r, r
	labels := container.New(axis{})
	for v := 100; v >= 30; v -= 10 {
		labels.Add(text(fmt.Sprintf("%d °C", v), 11, muted, false))
	}
	legend := container.NewHBox(text("●", 16, accent, false), text("CPU", 12, color.White, false),
		text("   ●", 16, teal, false), text("GPU", 12, color.White, false))
	head := container.NewBorder(nil, nil, text("Temperaturas (últimos 5 minutos)", 15, color.White, true), legend)
	return box(surface, container.NewBorder(head, nil, labels, nil, r))
}

// planRow muestra un plan y agrupa las acciones secundarias en un menú.
func planRow(p powermanager.PowerScheme, buttons *fyne.Container) fyne.CanvasObject {
	var items []*fyne.MenuItem
	for _, o := range buttons.Objects[1:] {
		b := o.(*widget.Button)
		items = append(items, fyne.NewMenuItem(b.Text, b.OnTapped))
	}
	var more *widget.Button
	more = widget.NewButtonWithIcon("", theme.MoreHorizontalIcon(), func() {
		c := fyne.CurrentApp().Driver().CanvasForObject(more)
		pos := fyne.CurrentApp().Driver().AbsolutePositionForObject(more)
		widget.ShowPopUpMenuAtPosition(fyne.NewMenu("", items...), c, pos.AddXY(0, more.Size().Height))
	})
	state, c := "Disponible", muted
	if p.Active {
		state, c = "● En uso ahora", teal
	}
	info := container.NewVBox(text(p.Name, 15, color.White, true), text(state, 12, c, false))
	actions := container.NewCenter(container.NewHBox(buttons.Objects[0], more))
	return box(surface, container.NewBorder(nil, nil, nil, actions, info))
}
