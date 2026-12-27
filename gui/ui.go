package main

import (
	"image/color"
	"math"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"corecontrol/automation"
)

var (
	bg      = color.NRGBA{14, 16, 19, 255}
	surface = color.NRGBA{24, 27, 31, 255}
	border  = color.NRGBA{46, 50, 57, 255}
	muted   = color.NRGBA{138, 150, 170, 255}
	accent  = color.NRGBA{240, 122, 26, 255}
)

type coreTheme struct{ fyne.Theme }

func (t coreTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return bg
	case theme.ColorNameOverlayBackground, theme.ColorNameMenuBackground:
		return surface
	case theme.ColorNameInputBackground, theme.ColorNameButton, theme.ColorNameInputBorder:
		return border
	case theme.ColorNamePrimary:
		return accent
	case theme.ColorNameForegroundOnPrimary:
		return color.White
	}
	return t.Theme.Color(n, theme.VariantDark)
}

func (t coreTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNamePadding:
		return 6
	case theme.SizeNameInnerPadding:
		return 10
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 8
	}
	return t.Theme.Size(n)
}

func text(s string, size float32, c color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(s, c)
	t.TextSize, t.TextStyle.Bold = size, bold
	return t
}

func box(fill color.Color, content fyne.CanvasObject) fyne.CanvasObject {
	r := canvas.NewRectangle(fill)
	r.CornerRadius, r.StrokeColor, r.StrokeWidth = 14, border, 1
	return container.NewStack(r, container.NewPadded(container.NewPadded(content)))
}

func card(title string, content fyne.CanvasObject) fyne.CanvasObject {
	return box(surface, container.NewVBox(text(title, 15, color.White, true), content))
}

// page arma el encabezado común: título a la izquierda y acción a la derecha.
func page(title string, action, body fyne.CanvasObject) fyne.CanvasObject {
	head := container.NewHBox(text(title, 26, color.White, true), layout.NewSpacer())
	if action != nil {
		head.Add(action)
	}
	return container.NewPadded(container.NewBorder(container.NewPadded(head), nil, nil, nil, body))
}

type gauge struct {
	value   *canvas.Text
	state   *canvas.Text
	ring    *canvas.Raster
	chart   *canvas.Raster
	temp    float64
	color   color.NRGBA
	history []float64
	anim    *fyne.Animation
	card    fyne.CanvasObject
}

func newGauge(name string) *gauge {
	g := &gauge{color: teal}
	g.value = text("--°", 48, color.White, true)
	g.state = text("Sin datos", 14, muted, false)
	g.value.Alignment, g.state.Alignment = fyne.TextAlignCenter, fyne.TextAlignCenter

	// Anillo de 270°, de 0 a 100 °C, con bordes suavizados.
	g.ring = canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		dx, dy := float64(x)-float64(w)/2, float64(y)-float64(h)/2
		r := math.Min(float64(w), float64(h)) / 2
		d := math.Hypot(dx, dy)
		cover := math.Max(0, math.Min(1, d-r*0.84)) * math.Max(0, math.Min(1, r-d))
		angle := math.Atan2(dx, -dy) * 180 / math.Pi
		if cover == 0 || math.Abs(angle) > 135 {
			return color.Transparent
		}
		c := border
		if (angle+135)/270 <= g.temp/100 {
			c = g.color
		}
		c.A = uint8(255 * cover)
		return c
	})
	g.ring.SetMinSize(fyne.NewSize(200, 200))

	center := container.NewCenter(container.NewVBox(g.value, g.state))
	g.card = card(name, container.NewVBox(container.NewStack(g.ring, center)))
	return g
}

func (g *gauge) set(temp float64, level automation.TemperatureLevel) {
	from := g.temp
	if g.anim != nil {
		g.anim.Stop()
	}
	g.anim = fyne.NewAnimation(400*time.Millisecond, func(p float32) {
		g.temp = from + (temp-from)*float64(p)
		g.ring.Refresh()
	})
	g.anim.Start()
	g.color = []color.NRGBA{teal, amber, red}[level]
	g.history = append(g.history, temp)
	if len(g.history) > 150 { // unos 5 minutos
		g.history = g.history[1:]
	}
	g.value.Text = fmtTemp(temp)
	g.state.Text = []string{"Normal", "Advertencia", "Crítica"}[level]
	g.state.Color = g.color
	g.value.Refresh()
	g.state.Refresh()
	g.ring.Refresh()
	g.chart.Refresh()
}

// shell crea la ventana principal con barra lateral.
func shell(names []string, icons []fyne.Resource, pages []fyne.CanvasObject, onShow []func()) fyne.CanvasObject {
	body := container.NewStack()
	buttons := make([]*widget.Button, len(names))
	menu := container.NewVBox(container.NewPadded(text("CoreControl", 20, color.White, true)))
	show := func(i int) {
		for j, b := range buttons {
			b.Importance = widget.LowImportance
			if i == j {
				b.Importance = widget.HighImportance
			}
			b.Refresh()
		}
		if onShow[i] != nil {
			onShow[i]()
		}
		body.Objects = []fyne.CanvasObject{pages[i]}
		body.Refresh()
	}
	for i := range names {
		buttons[i] = widget.NewButtonWithIcon(names[i], icons[i], func() { show(i) })
		buttons[i].Alignment = widget.ButtonAlignLeading
		menu.Add(buttons[i])
	}
	goTo = show
	show(0)
	side := canvas.NewRectangle(surface)
	side.SetMinSize(fyne.NewSize(190, 0))
	return container.NewBorder(nil, nil, container.NewStack(side, container.NewBorder(nil, container.NewPadded(sidebarFooter), nil, nil, container.NewPadded(menu))), nil, body)
}
