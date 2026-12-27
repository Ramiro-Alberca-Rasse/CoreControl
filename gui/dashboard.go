package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"corecontrol/configuration"
	"corecontrol/monitoring"
	"corecontrol/powermanager"
)

var (
	sidebarFooter fyne.CanvasObject
	goTo          func(int)
)

type dashboard struct {
	view    fyne.CanvasObject
	refresh func()
	update  func(reading)
	setPlan func(powermanager.PowerScheme)
}

// ringView dibuja un anillo de progreso (0 a 1).
func ringView(value *float64) *canvas.Raster {
	r := canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		dx, dy := float64(x)-float64(w)/2, float64(y)-float64(h)/2
		rad := math.Min(float64(w), float64(h)) / 2
		d := math.Hypot(dx, dy)
		a := math.Atan2(dx, -dy) * 180 / math.Pi
		if d > rad || d < rad*0.78 || math.Abs(a) > 140 {
			return color.Transparent
		}
		if (a+140)/280 <= *value {
			return teal
		}
		return border
	})
	r.SetMinSize(fyne.NewSize(130, 130))
	return r
}

// spark es el mini gráfico de las tarjetas superiores.
func spark(g *gauge, c color.NRGBA) *canvas.Raster {
	r := canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		data := g.history[max(0, len(g.history)-30):]
		if len(data) < 2 || w < 2 {
			return color.Transparent
		}
		at := func(v float64) float64 {
			return 2 + (1-math.Max(0, math.Min(1, (v-20)/80)))*float64(h-4)
		}
		step := float64(len(data)-1) / float64(w-1)
		return areaPixel(data, float64(x)*step, step, float64(y), float64(h), at, c)
	})
	r.SetMinSize(fyne.NewSize(120, 60))
	return r
}

func row(name string, value fyne.CanvasObject) fyne.CanvasObject {
	return container.NewBorder(nil, nil, text(name, 13, muted, false), value)
}

func newDashboard(cpu, gpu *gauge, cfg *configuration.Config, events *widget.Label, toggle, clearLog, saveLog *widget.Button,
	offline fyne.CanvasObject, setAuto func(bool), fail func(error)) *dashboard {

	val := func() *canvas.Text { return text("--", 14, color.White, true) }
	cpuName, gpuName := text("Procesador", 12, muted, false), text("Placa de video", 12, muted, false)
	cpuTile, gpuTile := text("Procesador", 12, muted, false), text("Placa de video", 12, muted, false)
	cpuSpark, gpuSpark := spark(cpu, accent), spark(gpu, teal)
	tile := func(title string, name *canvas.Text, g *gauge, s *canvas.Raster) fyne.CanvasObject {
		g.value.TextSize = 32
		g.value.Alignment, g.state.Alignment = fyne.TextAlignLeading, fyne.TextAlignLeading
		info := container.NewVBox(text(title, 15, color.White, true), name, g.value, g.state)
		return box(surface, container.NewBorder(nil, nil, info, nil, s))
	}

	// Plan actual
	activate := func(guid string) {
		if err := powermanager.SetActivePowerScheme(guid); err != nil {
			fail(err)
		}
	}
	quick := container.NewGridWithColumns(2)
	rules := container.NewVBox()
	var d *dashboard

	auto := false
	autoBox := container.NewStack()

	// Sensores y estado del sistema
	sCPU, sGPU, sHot := val(), val(), val()
	uCPU, uGPU, uRAM := val(), val(), val()
	load := 0.0
	ring := ringView(&load)
	percent := text("--%", 26, color.White, true)

	d = &dashboard{}
	d.setPlan = func(p powermanager.PowerScheme) {
		for _, o := range quick.Objects {
			b := o.(*widget.Button)
			b.Importance = widget.MediumImportance
			if b.Text == p.Name {
				b.Importance = widget.HighImportance
			}
			b.Refresh()
		}
	}
	d.refresh = func() {
		list, err := powermanager.GetListPowerSchemes()
		if err != nil {
			fail(err)
			return
		}
		names := map[string]string{}
		var active powermanager.PowerScheme
		quick.Objects = nil
		for _, p := range list {
			names[strings.ToLower(p.GUID)] = p.Name
			if p.Active {
				active = p
			}
			quick.Add(widget.NewButton(p.Name, func() { activate(p.GUID); d.setPlan(p) }))
		}
		d.setPlan(active)

		t, pp := cfg.Temperatures.CPU, cfg.PowerPlans
		rules.Objects = nil
		for _, r := range []struct {
			c          color.NRGBA
			when, guid string
		}{
			{teal, fmt.Sprintf("≤ %.0f °C", t.WarningReset), pp.NormalPlanGUID},
			{amber, fmt.Sprintf("≥ %.0f °C", t.Warning), pp.WarningPlanGUID},
			{red, fmt.Sprintf("≥ %.0f °C", t.Critical), pp.CriticalPlanGUID},
		} {
			name := names[strings.ToLower(r.guid)]
			if name == "" {
				name = "Sin asignar"
			}
			rules.Add(box(bg, container.NewHBox(text("●", 14, r.c, true), text(r.when+"  →  "+name, 13, color.White, false))))
		}
		rules.Refresh()
		auto = cfg.Automation.WarningAutoSwitch || cfg.Automation.CriticalAutoSwitch
		autoBox.Objects = []fyne.CanvasObject{newSwitch("Cambio automático", &auto, func() { setAuto(auto); d.refresh() })}
		autoBox.Refresh()
	}

	d.update = func(r reading) {
		var used, free float64
		var walk func(n *monitoring.HardwareNode, hw string)
		walk = func(n *monitoring.HardwareNode, hw string) {
			if n.HardwareId != "" {
				hw = strings.ToLower(n.HardwareId)
				if n.SensorId == "" {
					switch {
					case strings.Contains(hw, "cpu"):
						cpuName.Text, cpuTile.Text = n.Nombre, n.Nombre
					case strings.Contains(hw, "gpu"):
						gpuName.Text, gpuTile.Text = n.Nombre, n.Nombre
					}
				}
			}
			fields := strings.Fields(strings.ReplaceAll(n.Temperature, ",", "."))
			if len(fields) > 0 {
				v, err := strconv.ParseFloat(fields[0], 64)
				switch {
				case err != nil:
				case n.Type == "Load" && n.Nombre == "CPU Total":
					load, uCPU.Text, percent.Text = v/100, fmt.Sprintf("%.0f %%", v), fmt.Sprintf("%.0f%%", v)
				case n.Type == "Load" && n.Nombre == "GPU Core":
					uGPU.Text = fmt.Sprintf("%.0f %%", v)
				case hw == "/ram" && n.Nombre == "Memory Used":
					used = v
				case hw == "/ram" && n.Nombre == "Memory Available":
					free = v
				}
			}
			for i := range n.Children {
				walk(&n.Children[i], hw)
			}
		}
		walk(r.root, "")
		sCPU.Text, sGPU.Text = fmt.Sprintf("%.1f °C", r.cpu), fmt.Sprintf("%.1f °C", r.gpu)
		sHot.Text = "--"
		if r.hot > 0 {
			sHot.Text = fmt.Sprintf("%.1f °C", r.hot)
		}
		if used+free > 0 {
			uRAM.Text = fmt.Sprintf("%.1f / %.1f GB", used, used+free)
		}
		for _, o := range []fyne.CanvasObject{cpuName, gpuName, cpuTile, gpuTile, sCPU, sGPU, sHot, uCPU, uGPU, uRAM, percent, ring, cpuSpark, gpuSpark} {
			o.Refresh()
		}
	}

	sidebarFooter = box(bg, container.NewVBox(cpuName, gpuName))
	header := container.NewBorder(nil, nil, container.NewVBox(text("CoreControl", 24, color.White, true),
		text("Gestor de rendimiento y temperaturas", 13, muted, false)),
		container.NewHBox(toggle, widget.NewButtonWithIcon("Ayuda", theme.HelpIcon(), showHelp)))

	autoCard := card("Automatización", container.NewVBox(autoBox, rules,
		widget.NewButtonWithIcon("Editar reglas", theme.DocumentCreateIcon(), func() { goTo(2) })))
	logScroll := container.NewVScroll(events)
	logScroll.SetMinSize(fyne.NewSize(0, 130))

	d.view = container.NewPadded(container.NewVScroll(container.NewVBox(
		header, offline,
		container.NewGridWithColumns(2, tile("CPU", cpuTile, cpu, cpuSpark), tile("GPU", gpuTile, gpu, gpuSpark)),
		container.NewBorder(nil, nil, nil, autoCard, historyChart(cpu, gpu, cfg)),
		container.NewGridWithColumns(3,
			card("Sensores principales", container.NewVBox(row("CPU", sCPU), row("GPU", sGPU), row("GPU Hot Spot", sHot))),
			card("Estado del sistema", container.NewBorder(nil, nil, container.NewStack(ring, container.NewCenter(percent)), nil,
				container.NewVBox(row("Uso CPU", uCPU), row("Uso GPU", uGPU), row("RAM", uRAM)))),
			card("Controles rápidos", quick)),
		card("Registro de eventos", container.NewVBox(container.NewHBox(clearLog, saveLog), logScroll)),
	)))
	d.refresh()
	return d
}
