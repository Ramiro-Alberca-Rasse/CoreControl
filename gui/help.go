package main

import (
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

const helpText = `Después de descargar LibreHardwareMonitor:

1. Descomprimí el .zip en una carpeta (no tiene instalador).

2. Clic derecho en LibreHardwareMonitor.exe → Ejecutar como administrador.

3. Si pide instalar el driver PawnIO, aceptá. Sin él puede faltar la temperatura del CPU.

4. Activá Options → Remote Web Server → Run (puerto 8085). Dejá la autenticación desactivada, porque CoreControl no la admite. No abras ese puerto en el firewall.

5. Comprobalo entrando a http://localhost:8085/data.json desde el navegador: tiene que aparecer texto con los sensores.

6. En CoreControl, abrí Ajustes, asigná los tres planes y guardá. Después tocá Iniciar monitoreo.

LibreHardwareMonitor tiene que quedar abierto mientras usás CoreControl.

Tu configuración y el archivo errores.log están en %AppData%\CoreControl.`

func link(label, address string) *widget.Hyperlink {
	u, _ := url.Parse(address)
	return widget.NewHyperlink(label, u)
}

func showHelp() {
	w := fyne.CurrentApp().Driver().AllWindows()[0]
	steps := widget.NewLabel(helpText)
	steps.Wrapping = fyne.TextWrapWord
	links := container.NewHBox(
		link("Descargar LibreHardwareMonitor", "https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/latest"),
		link("Driver PawnIO", "https://pawnio.eu"),
	)
	d := dialog.NewCustom("Ayuda", "Cerrar", container.NewBorder(links, nil, nil, nil, container.NewVScroll(steps)), w)
	d.Resize(fyne.NewSize(640, 500))
	d.Show()
}
