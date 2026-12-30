# CoreControl

[English](#english) | [Español](#español)

---

<a id="english"></a>

## English

A Windows application that displays CPU and GPU temperatures and automatically switches power plans based on configurable temperature thresholds.

### Requirements

- Windows 10 or Windows 11.
- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor).

### LibreHardwareMonitor Setup

1. Extract the downloaded files and run LibreHardwareMonitor as administrator.
2. Install the PawnIO driver if prompted.
3. Enable `Options → Remote Web Server → Run` (port 8085), without authentication. Do not open the port in your firewall.
4. Keep LibreHardwareMonitor running while using CoreControl.

### Build from Source

You will need Go and a C compiler (required by Fyne). From the project's root directory, run:

```powershell
go mod tidy
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
```

### Usage

Open **Settings**, assign the power plans for each temperature state, save your configuration, and click **Start Monitoring**.

Closing the window minimizes CoreControl to the system tray, allowing monitoring to continue in the background. To completely exit the application, select **Exit** from its system tray icon.

---

<a id="español"></a>

## Español

Aplicación para Windows que muestra las temperaturas de CPU y GPU y cambia automáticamente los planes de energía según umbrales de temperatura configurables.

### Requisitos

- Windows 10 o Windows 11.
- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor).

### Configuración de LibreHardwareMonitor

1. Descomprimí los archivos descargados y ejecutá LibreHardwareMonitor como administrador.
2. Instalá el controlador PawnIO si el programa te lo solicita.
3. Activá `Options → Remote Web Server → Run` (puerto 8085), sin autenticación. No abras el puerto en el firewall.
4. Dejá LibreHardwareMonitor abierto mientras utilizás CoreControl.

### Compilar desde el código fuente

Necesitás Go y un compilador de C (requerido por Fyne). Desde la carpeta raíz del proyecto, ejecutá:

```powershell
go mod tidy
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
```

### Uso

Abrí **Ajustes**, asigná los planes de energía para cada estado de temperatura, guardá la configuración y presioná **Iniciar monitoreo**.

Al cerrar la ventana, CoreControl permanecerá en la bandeja del sistema y continuará monitoreando las temperaturas en segundo plano. Para cerrar completamente la aplicación, seleccioná **Salir** desde el ícono de la bandeja del sistema.
