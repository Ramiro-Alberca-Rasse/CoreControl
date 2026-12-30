package main

import (
	"context"
	"fmt"
	"image/color"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"corecontrol/automation"
	"corecontrol/configuration"
	"corecontrol/controller"
	"corecontrol/monitoring"
	"corecontrol/powermanager"
)

const configFile = "config.json"

var (
	teal  = color.NRGBA{76, 200, 100, 255}
	amber = color.NRGBA{244, 172, 50, 255}
	red   = color.NRGBA{235, 77, 86, 255}
)

// winPower detecta el plan activo con "powercfg /list", que no depende
// del idioma ni de la codificación de Windows.
type winPower struct{}

func (winPower) GetActivePowerScheme() (powermanager.PowerScheme, error) {
	list, err := powermanager.GetListPowerSchemes()
	for _, p := range list {
		if p.Active {
			return p, nil
		}
	}
	if err == nil {
		err = fmt.Errorf("no hay un plan activo")
	}
	return powermanager.PowerScheme{}, err
}

func (winPower) SetActivePowerScheme(guid string) error {
	return powermanager.SetActivePowerScheme(guid)
}

func fmtTemp(t float64) string { return fmt.Sprintf("%.0f°", t) }

type reading struct {
	cpu, gpu   float64
	hasC, hasG bool
	detail     string
	root       *monitoring.HardwareNode
	hot        float64
}

func readSensors(ctx context.Context, url string) (r reading, err error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return r, err
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return r, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return r, fmt.Errorf("HTTP %s", res.Status)
	}
	data, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return r, err
	}
	root, err := monitoring.ParseSensorData(data)
	if err != nil {
		return r, err
	}
	s := monitoring.ClassifyTemperatureSensors(monitoring.TemperatureSensorData(root))
	max := func(list []monitoring.TemperatureSensorFloat) (top float64, ok bool) {
		for _, x := range list {
			// "Distance to TjMax" es un margen, no una temperatura.
			if strings.Contains(strings.ToLower(x.Name), "distance") {
				continue
			}
			r.detail += fmt.Sprintf("%s: %.1f °C\n", x.Name, x.Value)
			if !ok || x.Value > top {
				top, ok = x.Value, true
			}
		}
		return
	}
	r.root = root
	r.cpu, r.hasC = max(s.Cpu)
	r.gpu, r.hasG = max(s.Gpu)
	// Las reglas usan GPU Core; el Hot Spot se muestra aparte.
	core := 0.0
	for _, x := range s.Gpu {
		switch x.Name {
		case "GPU Core":
			core = math.Max(core, x.Value)
		case "GPU Hot Spot":
			r.hot = math.Max(r.hot, x.Value)
		}
	}
	if core > 0 {
		r.gpu = core
	}
	return r, nil
}

var hexValue = regexp.MustCompile(`(?i)0x([0-9a-f]+)\s*$`)

func power(args ...string) (string, error) {
	out, err := powermanager.Command("powercfg", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("powercfg: %w: %s", err, out)
	}
	return string(out), nil
}

func readValue(guid, setting string) (int, error) {
	out, err := power("/query", guid, "SUB_PROCESSOR", setting)
	if err != nil {
		return 0, err
	}
	var values []int64
	for _, line := range strings.Split(out, "\n") {
		if m := hexValue.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			v, _ := strconv.ParseInt(m[1], 16, 64)
			values = append(values, v)
		}
	}
	if len(values) < 2 {
		return 0, fmt.Errorf("no se encontró el valor del procesador")
	}
	return int(values[len(values)-2]), nil // penúltimo: corriente alterna
}

func writeLimits(guid string, min, max int) error {
	// El mínimo pasa primero por 0 para que nunca supere al máximo.
	for _, s := range [][2]string{{"PROCTHROTTLEMIN", "0"}, {"PROCTHROTTLEMAX", strconv.Itoa(max)}, {"PROCTHROTTLEMIN", strconv.Itoa(min)}} {
		if _, err := power("/setacvalueindex", guid, "SUB_PROCESSOR", s[0], s[1]); err != nil {
			return err
		}
	}
	return nil
}

func parseLimits(a, b string) (int, int, error) {
	min, e1 := strconv.Atoi(strings.TrimSpace(a))
	max, e2 := strconv.Atoi(strings.TrimSpace(b))
	if e1 != nil || e2 != nil || min < 0 || max > 100 || min > max {
		return 0, 0, fmt.Errorf("usá enteros de 0 a 100, con el mínimo menor o igual al máximo")
	}
	return min, max, nil
}

func main() {
	event, first := singleInstance()
	if !first {
		return
	}
	dataErr := setupData()
	openLog()
	defer logPanic()
	a := app.NewWithID("com.corecontrol.desktop")
	a.Settings().SetTheme(coreTheme{theme.DefaultTheme()})
	w := a.NewWindow("CoreControl")
	a.SetIcon(appIcon)
	w.Resize(fyne.NewSize(1280, 800))
	fail := func(err error) {
		log.Println(err)
		dialog.ShowError(err, w)
	}

	cfg, loadErr := configuration.LoadConfig(configFile)
	if loadErr != nil {
		cfg = configuration.DefaultConfig()
	}
	url := a.Preferences().StringWithFallback("url", "http://localhost:8085/data.json")

	// ---------- Panel ----------
	cpu, gpu := newGauge("Procesador"), newGauge("Placa de video")
	status := widget.NewLabel("Monitoreo detenido.")
	status.Wrapping = fyne.TextWrapWord
	status.Hide()
	activeLabel := widget.NewLabel("")
	offline := box(surface, text("Sin conexión con los sensores. Abrí LibreHardwareMonitor y activá su servidor web.", 14, amber, true))
	offline.Hide()
	events := widget.NewLabel("Sin eventos.")
	var history []string
	logEvent := func(s string) {
		history = append([]string{time.Now().Format("15:04:05") + "  " + s}, history...)
		if len(history) > 200 {
			history = history[:200]
		}
		events.SetText(strings.Join(history, "\n"))
	}
	var dash *dashboard
	lastPlan := ""
	showActive := func(p powermanager.PowerScheme, err error) {
		if err != nil {
			activeLabel.SetText("Plan activo: no disponible")
			return
		}
		activeLabel.SetText("Plan activo: " + p.Name)
		if p.Name != lastPlan {
			lastPlan = p.Name
			logEvent("Plan activo: " + p.Name)
			if dash != nil {
				dash.setPlan(p)
			}
		}
	}

	var cancel context.CancelFunc
	var done chan struct{}
	toggle := widget.NewButtonWithIcon("Iniciar monitoreo", theme.MediaPlayIcon(), nil)
	toggle.Importance = widget.HighImportance
	stop := func() {
		if cancel == nil {
			return
		}
		cancel()
		<-done
		cancel = nil
		offline.Hide()
		toggle.SetText("Iniciar monitoreo")
		toggle.SetIcon(theme.MediaPlayIcon())
		status.SetText("Monitoreo detenido.")
		showActive(winPower{}.GetActivePowerScheme())
	}
	start := func() {
		ctx, c := context.WithCancel(context.Background())
		cancel, done = c, make(chan struct{})
		toggle.SetText("Detener monitoreo")
		toggle.SetIcon(theme.MediaStopIcon())
		status.SetText("Conectando con LibreHardwareMonitor…")
		conf, address, finished := cfg, url, done
		go func() {
			defer close(finished)
			defer logPanic()
			ctl := controller.NewControllerWithPowerManager(conf, winPower{})
			t := conf.Temperatures
			rules := automation.TemperatureRules{
				CPUWarning: t.CPU.Warning, CPUWarningReset: t.CPU.WarningReset,
				CPUCritical: t.CPU.Critical, CPUCriticalReset: t.CPU.CriticalReset,
				GPUWarning: t.GPU.Warning, GPUWarningReset: t.GPU.WarningReset,
				GPUCritical: t.GPU.Critical, GPUCriticalReset: t.GPU.CriticalReset,
			}
			failures, lost := 0, false
			var state, previous automation.ProtectionState
			// Al detener, restaura el plan normal si CoreControl lo había cambiado.
			defer ctl.Update(automation.ProtectionState{})
			tick := time.NewTicker(2 * time.Second)
			defer tick.Stop()
			for {
				r, err := readSensors(ctx, address)
				if err == nil && (!r.hasC || !r.hasG) {
					err = fmt.Errorf("faltan sensores de CPU o GPU")
				}
				var ctlErr error
				if err == nil {
					automation.EvaluateTemperatures(r.cpu, r.gpu, rules, &state)
					ctlErr = ctl.Update(state)
				}
				// Tras 5 lecturas fallidas se avisa; el plan actual no se toca.
				alert := ""
				if err != nil {
					failures++
					if failures == 5 {
						lost, alert = true, "Sin lectura de los sensores. Se mantiene el plan actual."
						log.Println("sensores:", err)
					}
				} else {
					if lost {
						lost, alert = false, "Se recuperó la lectura de los sensores."
						log.Println(alert)
					}
					failures = 0
				}
				active, activeErr := winPower{}.GetActivePowerScheme()
				now, before, isLost := state, previous, lost
				previous = state
				fyne.Do(func() {
					if ctx.Err() != nil {
						return
					}
					showActive(active, activeErr)
					if alert != "" {
						logEvent(alert)
						a.SendNotification(fyne.NewNotification("CoreControl", alert))
						if isLost {
							for _, g := range []*gauge{cpu, gpu} {
								g.value.Text, g.state.Text = "--°", "Sin lectura"
								g.value.Refresh()
								g.state.Refresh()
							}
						}
					}
					if err != nil {
						status.SetText("Sin lectura: " + err.Error())
						status.Show()
						offline.Show()
						return
					}
					status.Hide()
					offline.Hide()
					cpu.set(r.cpu, now.CPU.Level)
					gpu.set(r.gpu, now.GPU.Level)
					dash.update(r)
					names := []string{"normal", "advertencia", "crítica"}
					if now.CPU.Level != before.CPU.Level && conf.Notifications.Recovery && now.CPU.Level == 0 {
						a.SendNotification(fyne.NewNotification("CoreControl", "CPU recuperada"))
					}
					if now.GPU.Level != before.GPU.Level && conf.Notifications.Recovery && now.GPU.Level == 0 {
						a.SendNotification(fyne.NewNotification("CoreControl", "GPU recuperada"))
					}
					for i, p := range [][2]automation.TemperatureLevel{{before.CPU.Level, now.CPU.Level}, {before.GPU.Level, now.GPU.Level}} {
						if p[0] == p[1] {
							continue
						}
						msg := []string{"CPU", "GPU"}[i] + ": temperatura " + names[p[1]]
						logEvent(msg)
						if (p[1] > p[0] && p[1] == 1 && conf.Notifications.Warning) || (p[1] == 2 && conf.Notifications.Critical) {
							a.SendNotification(fyne.NewNotification("CoreControl", msg))
						}
					}
					if ctlErr != nil {
						log.Println("controlador:", ctlErr)
						logEvent("Error al cambiar de plan: " + ctlErr.Error())
					}
				})
				select {
				case <-ctx.Done():
					return
				case <-tick.C:
				}
			}
		}()
	}
	toggle.OnTapped = func() {
		if cancel == nil {
			start()
		} else {
			stop()
		}
	}
	clearLog := widget.NewButtonWithIcon("Limpiar", theme.DeleteIcon(), func() {
		history = nil
		events.SetText("Sin eventos.")
	})
	saveLog := widget.NewButtonWithIcon("Guardar log", theme.DownloadIcon(), func() {
		if err := os.WriteFile("corecontrol.log", []byte(strings.Join(history, "\n")), 0644); err != nil {
			fail(err)
			return
		}
		dialog.ShowInformation("CoreControl", "Se guardó corecontrol.log", w)
	})
	setAuto := func(on bool) {
		next := cfg
		next.Automation.WarningAutoSwitch, next.Automation.CriticalAutoSwitch = on, on
		pp := next.PowerPlans
		if on && (pp.NormalPlanGUID == "" || pp.WarningPlanGUID == "" || pp.CriticalPlanGUID == "") {
			fail(fmt.Errorf("primero asigná los tres planes en Ajustes"))
			return
		}
		if err := configuration.SaveConfig(configFile, next); err != nil {
			fail(err)
			return
		}
		running := cancel != nil
		stop()
		cfg = next
		if running {
			start()
		}
	}
	dash = newDashboard(cpu, gpu, &cfg, events, toggle, clearLog, saveLog, container.NewVBox(offline, status), setAuto, fail)

	// ---------- Planes ----------
	planBox := container.NewVBox()
	var refreshPlans func()
	edit := func(p powermanager.PowerScheme) {
		min, err := readValue(p.GUID, "PROCTHROTTLEMIN")
		if err != nil {
			fail(err)
			return
		}
		max, err := readValue(p.GUID, "PROCTHROTTLEMAX")
		if err != nil {
			fail(err)
			return
		}
		lo, hi := widget.NewEntry(), widget.NewEntry()
		lo.SetText(strconv.Itoa(min))
		hi.SetText(strconv.Itoa(max))
		dialog.ShowForm("Editar "+p.Name, "Guardar", "Cancelar", []*widget.FormItem{
			widget.NewFormItem("Mínimo (%)", lo), widget.NewFormItem("Máximo (%)", hi),
		}, func(ok bool) {
			if !ok {
				return
			}
			min, max, err := parseLimits(lo.Text, hi.Text)
			if err == nil {
				err = writeLimits(p.GUID, min, max)
			}
			// Reactivar aplica los cambios si es el plan en uso.
			if now, e := (winPower{}).GetActivePowerScheme(); err == nil && e == nil && now.GUID == p.GUID {
				err = powermanager.SetActivePowerScheme(p.GUID)
			}
			if err != nil {
				fail(err)
			}
		}, w)
	}
	refreshPlans = func() {
		list, err := powermanager.GetListPowerSchemes()
		if err != nil {
			fail(err)
			return
		}
		registered, err := configuration.CustomPlans()
		if err != nil {
			fail(err)
			return
		}
		mine := map[string]bool{}
		for _, c := range registered {
			mine[strings.ToLower(c.GUID)] = true
		}
		planBox.Objects = nil
		for _, p := range list {
			on := widget.NewButton("Activar", func() {
				if err := powermanager.SetActivePowerScheme(p.GUID); err != nil {
					fail(err)
				}
				refreshPlans()
				showActive(winPower{}.GetActivePowerScheme())
			})
			if p.Active {
				on.Disable()
			}
			buttons := container.NewHBox(on, widget.NewButtonWithIcon("Editar", theme.DocumentCreateIcon(), func() { edit(p) }))
			if !mine[strings.ToLower(p.GUID)] {
				buttons.Add(widget.NewButton("Registrar como propio", func() {
					dialog.ShowConfirm("Registrar plan", "Registrá solo planes creados por vos. ¿Continuar?", func(ok bool) {
						if !ok {
							return
						}
						if err := configuration.RegisterCustomPlan(p.GUID, p.Name); err != nil {
							fail(err)
						}
						refreshPlans()
					}, w)
				}))
			} else {
				del := widget.NewButtonWithIcon("Eliminar", theme.DeleteIcon(), func() {
					dialog.ShowConfirm("Eliminar plan", "¿Eliminar "+p.Name+"?", func(ok bool) {
						if !ok {
							return
						}
						now, err := (winPower{}).GetActivePowerScheme()
						pp := cfg.PowerPlans
						for _, used := range []string{now.GUID, pp.NormalPlanGUID, pp.WarningPlanGUID, pp.CriticalPlanGUID} {
							if err == nil && strings.EqualFold(used, p.GUID) {
								err = fmt.Errorf("el plan está activo o asignado en Ajustes")
							}
						}
						if err == nil {
							_, err = power("/delete", p.GUID)
						}
						if err == nil {
							err = configuration.UnregisterCustomPlan(p.GUID)
						}
						if err != nil {
							fail(err)
						}
						refreshPlans()
					}, w)
				})
				del.Importance = widget.DangerImportance
				buttons.Add(del)
			}
			planBox.Add(planRow(p, buttons))
		}
		planBox.Refresh()
	}
	create := widget.NewButtonWithIcon("Crear plan", theme.ContentAddIcon(), func() {
		list, err := powermanager.GetListPowerSchemes()
		if err != nil {
			fail(err)
			return
		}
		ids := map[string]string{}
		var options []string
		for _, p := range list {
			label := p.Name + " (" + p.GUID[:8] + ")"
			ids[label], options = p.GUID, append(options, label)
		}
		base := widget.NewSelect(options, nil)
		base.SetSelectedIndex(0)
		name, lo, hi := widget.NewEntry(), widget.NewEntry(), widget.NewEntry()
		lo.SetText("5")
		hi.SetText("80")
		dialog.ShowForm("Nuevo plan", "Crear", "Cancelar", []*widget.FormItem{
			widget.NewFormItem("Basado en", base), widget.NewFormItem("Nombre", name),
			widget.NewFormItem("Mínimo (%)", lo), widget.NewFormItem("Máximo (%)", hi),
		}, func(ok bool) {
			if !ok {
				return
			}
			min, max, err := parseLimits(lo.Text, hi.Text)
			if err == nil {
				var p powermanager.PowerScheme
				p, err = powermanager.CreateCustomPlan(ids[base.Selected], name.Text, min, max)
				if err == nil {
					err = configuration.RegisterCustomPlan(p.GUID, p.Name)
				}
			}
			if err != nil {
				fail(err)
			}
			refreshPlans()
		}, w)
	})
	create.Importance = widget.HighImportance
	plans := page("Planes de energía", create, container.NewVScroll(planBox))

	// ---------- Ajustes ----------
	settingsBox := container.NewStack()
	buildSettings := func() {
		draft := cfg
		list, err := powermanager.GetListPowerSchemes()
		if err != nil {
			fail(err)
		}
		planSelect := func(target *string) *widget.Select {
			ids := map[string]string{}
			var options []string
			current := ""
			for _, p := range list {
				label := p.Name + " (" + p.GUID[:8] + ")"
				ids[label], options = p.GUID, append(options, label)
				if strings.EqualFold(p.GUID, *target) {
					current = label
				}
			}
			s := widget.NewSelect(options, nil)
			s.SetSelected(current)
			s.OnChanged = func(v string) { *target = ids[v] }
			return s
		}
		var fields []*widget.Entry
		var targets []*float64
		thresholds := func(title string, t *configuration.TemperatureThresholds) fyne.CanvasObject {
			form := widget.NewForm()
			labels := []string{"Advertencia", "Vuelve a normal", "Crítica", "Sale de crítica"}
			for i, v := range []*float64{&t.Warning, &t.WarningReset, &t.Critical, &t.CriticalReset} {
				e := widget.NewEntry()
				e.SetText(strconv.FormatFloat(*v, 'f', -1, 64))
				fields, targets = append(fields, e), append(targets, v)
				form.Append(labels[i]+" (°C)", e)
			}
			return card(title, form)
		}
		address := widget.NewEntry()
		address.SetText(url)
		save := widget.NewButtonWithIcon("Guardar cambios", theme.DocumentSaveIcon(), func() {
			for i, e := range fields {
				v, err := strconv.ParseFloat(strings.ReplaceAll(strings.TrimSpace(e.Text), ",", "."), 64)
				if err != nil {
					fail(fmt.Errorf("temperatura inválida: %q", e.Text))
					return
				}
				*targets[i] = v
			}
			au, pp := draft.Automation, draft.PowerPlans
			if (au.WarningAutoSwitch && pp.WarningPlanGUID == "") || (au.CriticalAutoSwitch && pp.CriticalPlanGUID == "") ||
				(au.RestoreNormalPlan && (au.WarningAutoSwitch || au.CriticalAutoSwitch) && pp.NormalPlanGUID == "") {
				fail(fmt.Errorf("elegí los planes que va a usar la automatización"))
				return
			}
			v := strings.TrimSpace(address.Text)
			if !strings.HasPrefix(v, "http://") && !strings.HasPrefix(v, "https://") {
				fail(fmt.Errorf("la dirección debe empezar con http:// o https://"))
				return
			}
			if err := configuration.SaveConfig(configFile, draft); err != nil {
				fail(err)
				return
			}
			running := cancel != nil
			stop()
			cfg, url = draft, v
			a.Preferences().SetString("url", v)
			if running {
				start()
			}
			dialog.ShowInformation("CoreControl", "Cambios guardados.", w)
		})
		save.Importance = widget.HighImportance
		au, no := &draft.Automation, &draft.Notifications
		settingsBox.Objects = []fyne.CanvasObject{page("Ajustes", save, container.NewVScroll(container.NewVBox(
			container.NewGridWithColumns(2, thresholds("Umbrales CPU", &draft.Temperatures.CPU), thresholds("Umbrales GPU", &draft.Temperatures.GPU)),
			card("Planes por estado", widget.NewForm(
				widget.NewFormItem("Normal", planSelect(&draft.PowerPlans.NormalPlanGUID)),
				widget.NewFormItem("Advertencia", planSelect(&draft.PowerPlans.WarningPlanGUID)),
				widget.NewFormItem("Crítico", planSelect(&draft.PowerPlans.CriticalPlanGUID)),
			)),
			card("Automatización", container.NewVBox(
				newSwitch("Cambiar de plan en advertencia", &au.WarningAutoSwitch),
				newSwitch("Cambiar de plan en estado crítico", &au.CriticalAutoSwitch),
				newSwitch("Restaurar el plan normal al recuperarse", &au.RestoreNormalPlan),
			)),
			card("Notificaciones", container.NewHBox(
				newSwitch("Advertencias", &no.Warning), newSwitch("Críticas", &no.Critical), newSwitch("Recuperación", &no.Recovery),
			)),
			card("Dirección de LibreHardwareMonitor", address),
		)))}
		settingsBox.Refresh()
	}

	w.SetContent(shell(
		[]string{"Inicio", "Planes", "Ajustes"},
		[]fyne.Resource{iconPanel, iconPlans, iconSettings},
		[]fyne.CanvasObject{dash.view, plans, settingsBox},
		[]func(){dash.refresh, refreshPlans, buildSettings},
	))
	quit := func() {
		stop()
		a.Quit()
	}
	w.SetCloseIntercept(quit)
	if tray, ok := a.(desktop.App); ok {
		exit := fyne.NewMenuItem("Salir", quit)
		exit.IsQuit = true
		tray.SetSystemTrayMenu(fyne.NewMenu("CoreControl", fyne.NewMenuItem("Abrir", w.Show), exit))
		tray.SetSystemTrayIcon(appIcon)
		w.SetCloseIntercept(w.Hide) // sigue monitoreando en la bandeja
	}
	showActive(winPower{}.GetActivePowerScheme())
	if loadErr != nil {
		fail(fmt.Errorf("se usan los valores predeterminados: %w", loadErr))
	}
	if dataErr != nil {
		fail(fmt.Errorf("no se pudo usar la carpeta de datos: %w", dataErr))
	}
	onSecondLaunch(event, func() {
		fyne.Do(func() {
			w.Show()
			w.RequestFocus()
		})
	})
	w.ShowAndRun()
}
