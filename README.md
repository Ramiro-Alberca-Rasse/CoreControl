# CoreControl

<p align="center">
  <img src="https://img.shields.io/badge/Language-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" />
  <img src="https://img.shields.io/badge/Platform-Windows%2010%20%2F%2011-0078D4?style=for-the-badge&logo=windows&logoColor=white" />
  <img src="https://img.shields.io/badge/GUI-Fyne-6C8EBF?style=for-the-badge" />
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Version-0.9.0-E87919?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Status-Active%20Development-2EA44F?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Release-Pre--release-orange?style=for-the-badge" />
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Hardware-LibreHardwareMonitor-7CBA3D?style=for-the-badge" />
  <img src="https://img.shields.io/badge/Power-Windows%20Power%20Management-555555?style=for-the-badge" />
</p>

<p align="center">
  <strong>Monitor temperatures. Manage performance. Automate power plans.</strong>
</p>

<p align="center">
  A lightweight Windows desktop application for monitoring CPU and GPU temperatures and automatically managing Windows power plans.
</p>

<p align="center">
  <a href="#english">English</a> · <a href="#español">Español</a>
</p>

---

<a id="english"></a>

# English

## Overview

**CoreControl** is a Windows desktop application built with Go and Fyne that combines hardware temperature monitoring with automatic Windows power plan management.

It uses [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) to retrieve hardware sensor data and allows users to configure temperature thresholds that trigger automatic power plan changes.

The goal is simple: make it easier to manage system temperatures and performance without manually switching power plans.

## Features

- **CPU and GPU monitoring** — Track processor and graphics card temperatures in real time.
- **Temperature history** — Visualize temperature changes through live graphs.
- **Automatic power management** — Switch between Windows power plans according to configurable temperature thresholds.
- **Custom temperature rules** — Configure warning, critical and recovery thresholds independently for CPU and GPU.
- **Power plan management** — View, activate, edit and create Windows power plans.
- **Quick controls** — Manually switch between available power plans directly from the dashboard.
- **System notifications** — Receive notifications when temperatures reach warning or critical levels and when hardware recovers.
- **Event log** — Keep track of power plan changes and temperature state transitions.
- **System tray support** — Continue monitoring in the background when the main window is closed.

## Dashboard

The main dashboard provides an overview of your system's thermal and power status.

![CoreControl Dashboard](docs/images/dashboard.png)

*Replace this image path with the actual location of your screenshot in the repository.*

## Requirements

- Windows 10 or Windows 11.
- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) running with its Remote Web Server enabled.

## Installation

1. Open the [Releases](../../releases) section of this repository.
2. Download the latest `CoreControl.exe`.
3. Download and extract [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor).
4. Configure its Remote Web Server as described below.
5. Launch `CoreControl.exe`.

No Go installation or compiler is required when using the precompiled executable.

## LibreHardwareMonitor Setup

CoreControl retrieves hardware sensor information through LibreHardwareMonitor's built-in web server.

1. Extract LibreHardwareMonitor and run it as administrator.
2. Install the PawnIO driver if prompted.
3. Open:

   `Options → Remote Web Server → Run`

4. Use the default port `8085`.
5. Keep LibreHardwareMonitor running while using CoreControl.

The default CoreControl endpoint is:

`http://localhost:8085/data.json`

**Security note:** Keep the web server restricted to local access. Do not expose its unauthenticated endpoint to the internet or an untrusted network.

## Usage

### 1. Start monitoring

Open CoreControl and click **Start Monitoring**.

The dashboard will begin displaying CPU and GPU temperatures and updating the temperature graphs.

### 2. Configure power plans

Open **Settings** and assign a Windows power plan to each temperature state:

- Normal
- Warning
- Critical

You can also configure the temperature thresholds that determine when each state is triggered or cleared.

### 3. Enable automatic switching

Enable automatic power plan switching to let CoreControl manage the selected plans according to the configured temperature rules.

You can independently configure automatic switching for warning and critical states.

### 4. Manage power plans

The **Power Plans** section allows you to:

- View available Windows power plans.
- Activate a plan manually.
- Edit processor minimum and maximum performance settings.
- Create custom power plans based on existing plans.
- Register and manage custom plans.

### 5. Run in the background

Closing the main window minimizes CoreControl to the system tray.

Monitoring can continue in the background. To completely close the application, select **Exit** from the system tray menu.

## Build from Source

CoreControl is written in Go and uses [Fyne](https://fyne.io/) for its graphical interface.

### Prerequisites

- Go.
- A C compiler supported by Fyne.
- Git.

### Build

Clone the repository:

```bash
git clone <repository-url>
cd CoreControl
```

Download dependencies:

```bash
go mod tidy
```

Build the Windows executable:

```powershell
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
```

The executable will be generated at:

`dist/CoreControl.exe`

## Technology Stack

- **Go** — Application logic and system integration.
- **Fyne** — Desktop graphical user interface.
- **LibreHardwareMonitor** — Hardware sensor monitoring.
- **Windows powercfg** — Windows power plan management.

## Project Status

CoreControl is an actively developed project. Feedback, bug reports and suggestions are welcome.

If you encounter an issue, please open a GitHub issue and include relevant details about your Windows version, hardware and the steps required to reproduce the problem.

## Contributing

Contributions and suggestions are welcome.

If you would like to improve CoreControl, feel free to open an issue or submit a pull request.

## License

See the [LICENSE](LICENSE) file for licensing information.

---

<a id="español"></a>

# Español

## Descripción

**CoreControl** es una aplicación de escritorio para Windows desarrollada en Go y Fyne que combina el monitoreo de temperaturas del hardware con la administración automática de los planes de energía de Windows.

Utiliza [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) para obtener información de los sensores del equipo y permite configurar umbrales de temperatura que activan cambios automáticos en los planes de energía.

El objetivo es simple: facilitar el control de las temperaturas y el rendimiento del sistema sin tener que cambiar manualmente los planes de energía.

## Características

- **Monitoreo de CPU y GPU** — Consultá las temperaturas del procesador y la placa de video en tiempo real.
- **Historial de temperaturas** — Visualizá los cambios de temperatura mediante gráficos.
- **Administración automática de energía** — Cambiá los planes de energía de Windows según umbrales de temperatura configurables.
- **Reglas de temperatura personalizadas** — Configurá umbrales de advertencia, temperatura crítica y recuperación de forma independiente para CPU y GPU.
- **Administración de planes de energía** — Consultá, activá, editá y creá planes de energía de Windows.
- **Controles rápidos** — Cambiá manualmente entre los planes disponibles desde el panel principal.
- **Notificaciones del sistema** — Recibí avisos cuando las temperaturas alcancen niveles de advertencia o críticos y cuando el hardware se recupere.
- **Registro de eventos** — Consultá los cambios de planes de energía y las transiciones entre estados de temperatura.
- **Funcionamiento en segundo plano** — Continuá monitoreando el equipo desde la bandeja del sistema al cerrar la ventana principal.

## Panel principal

El dashboard permite visualizar de un vistazo el estado térmico y energético del equipo.

![Panel principal de CoreControl](docs/images/dashboard.png)

*Reemplazá esta ruta por la ubicación real de la captura dentro del repositorio.*

## Requisitos

- Windows 10 o Windows 11.
- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor) ejecutándose con su servidor web remoto habilitado.

## Instalación

1. Entrá en la sección [Releases](../../releases) del repositorio.
2. Descargá la última versión de `CoreControl.exe`.
3. Descargá y descomprimí [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor).
4. Configurá su servidor web remoto siguiendo las instrucciones de abajo.
5. Ejecutá `CoreControl.exe`.

Si utilizás el ejecutable compilado, no necesitás instalar Go ni un compilador.

## Configuración de LibreHardwareMonitor

CoreControl obtiene la información de los sensores mediante el servidor web integrado de LibreHardwareMonitor.

1. Descomprimí LibreHardwareMonitor y ejecutalo como administrador.
2. Instalá el controlador PawnIO si el programa te lo solicita.
3. Abrí:

   `Options → Remote Web Server → Run`

4. Utilizá el puerto predeterminado `8085`.
5. Dejá LibreHardwareMonitor abierto mientras utilizás CoreControl.

La dirección predeterminada que utiliza CoreControl es:

`http://localhost:8085/data.json`

**Seguridad:** Mantené el servidor web restringido al acceso local. No expongas su endpoint sin autenticación a internet ni a redes que no sean de confianza.

## Uso

### 1. Iniciar el monitoreo

Abrí CoreControl y presioná **Iniciar monitoreo**.

El panel comenzará a mostrar las temperaturas de CPU y GPU y actualizará los gráficos.

### 2. Configurar los planes de energía

Entrá en **Ajustes** y asigná un plan de energía de Windows a cada estado:

- Normal
- Advertencia
- Crítico

También podés configurar los umbrales de temperatura que determinan cuándo se activa cada estado y cuándo se restablece.

### 3. Activar el cambio automático

Activá el cambio automático de planes de energía para que CoreControl administre los planes seleccionados según las reglas configuradas.

Podés habilitar de forma independiente los cambios automáticos para los estados de advertencia y crítico.

### 4. Administrar los planes de energía

La sección **Planes** permite:

- Consultar los planes de energía disponibles.
- Activar un plan manualmente.
- Editar los valores mínimos y máximos de rendimiento del procesador.
- Crear planes personalizados basados en planes existentes.
- Registrar y administrar planes personalizados.

### 5. Funcionamiento en segundo plano

Al cerrar la ventana principal, CoreControl se minimiza en la bandeja del sistema.

El monitoreo puede continuar funcionando en segundo plano. Para cerrar completamente la aplicación, seleccioná **Salir** desde el menú del ícono de la bandeja.

## Compilar desde el código fuente

CoreControl está desarrollado en Go y utiliza [Fyne](https://fyne.io/) para su interfaz gráfica.

### Requisitos para compilar

- Go.
- Un compilador de C compatible con Fyne.
- Git.

### Compilación

Cloná el repositorio:

```bash
git clone <repository-url>
cd CoreControl
```

Descargá las dependencias:

```bash
go mod tidy
```

Compilá el ejecutable para Windows:

```powershell
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
```

El ejecutable se generará en:

`dist/CoreControl.exe`

## Tecnologías utilizadas

- **Go** — Lógica de la aplicación e integración con el sistema.
- **Fyne** — Interfaz gráfica de escritorio.
- **LibreHardwareMonitor** — Monitoreo de sensores del hardware.
- **Windows powercfg** — Administración de los planes de energía de Windows.

## Estado del proyecto

CoreControl es un proyecto en desarrollo activo. Las opiniones, reportes de errores y sugerencias son bienvenidos.

Si encontrás un problema, podés abrir un issue en GitHub e incluir información sobre tu versión de Windows, hardware y los pasos necesarios para reproducirlo.

## Contribuciones

Las contribuciones y sugerencias son bienvenidas.

Si querés ayudar a mejorar CoreControl, podés abrir un issue o enviar un pull request.

## Licencia

Consultá el archivo [LICENSE](LICENSE) para conocer las condiciones de uso y distribución del proyecto.
