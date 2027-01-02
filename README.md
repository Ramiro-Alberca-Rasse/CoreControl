CoreControl
<p align="center">
  <strong>Monitor temperatures. Manage performance. Automate power plans.</strong>
</p><p align="center">
  <img src="https://img.shields.io/badge/Language-Go-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/Platform-Windows%2010%20%2F%2011-0078D4?style=for-the-badge&logo=windows&logoColor=white" alt="Windows 10 and 11" />
  <img src="https://img.shields.io/badge/GUI-Fyne-6C8EBF?style=for-the-badge" alt="Fyne" />
</p><p align="center">
  <img src="https://img.shields.io/badge/Version-0.9.0-E87919?style=for-the-badge" alt="Version 0.9.0" />
  <img src="https://img.shields.io/badge/Status-Active%20Development-2EA44F?style=for-the-badge" alt="Active development" />
  <img src="https://img.shields.io/badge/Hardware-LibreHardwareMonitor-7CBA3D?style=for-the-badge" alt="LibreHardwareMonitor" />
</p><p align="center">
  <img src="docs/images/dashboard.png" width="900" alt="CoreControl dashboard" />
</p><p align="center">
  A Windows desktop application for monitoring CPU and GPU temperatures and automatically managing Windows power plans.
</p><p align="center">
  <a href="#english">English</a> · <a href="#español">Español</a>
</p><a id="english"></a>
English
Overview
CoreControl is a Windows desktop application built with Go and Fyne that combines hardware temperature monitoring with Windows power plan management.

It uses LibreHardwareMonitor to retrieve hardware sensor data and lets users configure temperature thresholds that can trigger automatic power plan changes.

The goal is to make it easier to manage system temperatures and performance without manually switching power plans.
Features
- CPU and GPU monitoring — View processor and graphics card temperatures.
- Temperature history — Visualize temperature changes with graphs.
- Automatic power management — Switch Windows power plans according to configured temperature thresholds.
- Custom temperature rules — Configure temperature states and thresholds.
- Power plan management — View and activate available Windows power plans, and manage custom plans.
- Quick controls — Switch between power plans directly from the dashboard.
- System notifications — Receive alerts for supported temperature state changes.
- Event log — Review power plan changes and monitoring events.
- System tray support — Keep the application running in the background when the main window is closed.
Requirements
- Windows 10 or Windows 11.
- LibreHardwareMonitor with its Remote Web Server enabled.
Installation
1. Open the Releases page.
2. Download the latest CoreControl.exe.
3. Download and extract LibreHardwareMonitor.
4. Configure its Remote Web Server as described below.
5. Run CoreControl.exe.
The precompiled executable does not require Go or a C compiler to be installed.
LibreHardwareMonitor setup
CoreControl reads hardware sensor information from LibreHardwareMonitor's built-in web server.
1. Extract LibreHardwareMonitor and run it as administrator.
2. Install the PawnIO driver if prompted.
3. In LibreHardwareMonitor, open Options → Remote Web Server → Run.
4. Use the default port 8085.
5. Keep LibreHardwareMonitor running while using CoreControl.
The default endpoint is:

http://localhost:8085/data.json

Security: Keep the web server restricted to local access. Do not expose its unauthenticated endpoint to the internet or an untrusted network.
Usage
Start monitoring
Open CoreControl and click Start Monitoring. The dashboard displays CPU and GPU temperatures and updates the temperature graphs.
Configure power plans
Open Settings and assign a Windows power plan to each temperature state available in the application. Configure the relevant thresholds and save your settings.
Enable automatic switching
Enable automatic power plan switching to let CoreControl manage the selected plans according to your configured rules.
Manage power plans
The Power Plans section lets you view available Windows power plans and use the plan-management options provided by the application.
Run in the background
Closing the main window minimizes CoreControl to the system tray. Monitoring can continue in the background. To exit completely, select Exit from the system tray menu.
Build from source
CoreControl is written in Go and uses Fyne for its graphical interface.
Prerequisites
- Go.
- A C compiler supported by Fyne.
- Git.
Build
Clone the repository:
git clone <YOUR-REPOSITORY-URL>
cd CoreControl
Download dependencies:
go mod tidy
Build the Windows executable from the project root:
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
The executable will be generated at dist/CoreControl.exe.
Technology stack
- Go — Application logic and system integration.
- Fyne — Desktop graphical user interface.
- LibreHardwareMonitor — Hardware sensor monitoring.
- Windows powercfg — Windows power plan management.
Project status
CoreControl is under active development. Feedback, bug reports and suggestions are welcome.

If you encounter an issue, open a GitHub issue and include relevant details about your Windows version, hardware and the steps needed to reproduce the problem.
Contributing
Contributions and suggestions are welcome. Open an issue to discuss a proposed change or submit a pull request.
License
CoreControl is licensed under the MIT License. See the LICENSE file for details.
<a id="español"></a>
Español
Descripción
CoreControl es una aplicación de escritorio para Windows desarrollada en Go y Fyne que combina el monitoreo de temperaturas del hardware con la administración de los planes de energía de Windows.

Utiliza LibreHardwareMonitor para obtener información de los sensores del equipo y permite configurar umbrales de temperatura que pueden activar cambios automáticos en los planes de energía.

El objetivo es facilitar el control de las temperaturas y el rendimiento del sistema sin tener que cambiar manualmente los planes de energía.
Características
- Monitoreo de CPU y GPU — Consultá las temperaturas del procesador y la placa de video.
- Historial de temperaturas — Visualizá los cambios de temperatura mediante gráficos.
- Administración automática de energía — Cambiá los planes de energía de Windows según los umbrales configurados.
- Reglas de temperatura personalizadas — Configurá los estados y umbrales de temperatura.
- Administración de planes de energía — Consultá y activá planes de energía de Windows y utilizá las opciones de administración de planes personalizados.
- Controles rápidos — Cambiá entre planes de energía directamente desde el panel principal.
- Notificaciones del sistema — Recibí avisos ante los cambios de estado de temperatura que admite la aplicación.
- Registro de eventos — Consultá los cambios de planes y los eventos del monitoreo.
- Funcionamiento en segundo plano — Mantené la aplicación funcionando desde la bandeja del sistema al cerrar la ventana principal.
Requisitos
- Windows 10 o Windows 11.
- LibreHardwareMonitor con su servidor web remoto habilitado.
Instalación
1. Entrá en la sección Releases.
2. Descargá la última versión de CoreControl.exe.
3. Descargá y descomprimí LibreHardwareMonitor.
4. Configurá su servidor web remoto siguiendo las instrucciones de abajo.
5. Ejecutá CoreControl.exe.
El ejecutable compilado no requiere que tengas Go ni un compilador de C instalado.
Configuración de LibreHardwareMonitor
CoreControl obtiene la información de los sensores mediante el servidor web integrado de LibreHardwareMonitor.
1. Descomprimí LibreHardwareMonitor y ejecutalo como administrador.
2. Instalá el controlador PawnIO si el programa te lo solicita.
3. En LibreHardwareMonitor, abrí Options → Remote Web Server → Run.
4. Utilizá el puerto predeterminado 8085.
5. Dejá LibreHardwareMonitor abierto mientras utilizás CoreControl.
La dirección predeterminada es:

http://localhost:8085/data.json

Seguridad: Mantené el servidor web restringido al acceso local. No expongas su endpoint sin autenticación a internet ni a redes que no sean de confianza.
Uso
Iniciar el monitoreo
Abrí CoreControl y presioná Iniciar monitoreo. El panel mostrará las temperaturas de CPU y GPU y actualizará los gráficos.
Configurar los planes de energía
Entrá en Ajustes, asigná los planes de energía a los estados de temperatura disponibles en la aplicación, configurá los umbrales correspondientes y guardá los cambios.
Activar el cambio automático
Activá el cambio automático de planes de energía para que CoreControl administre los planes seleccionados según las reglas configuradas.
Administrar los planes de energía
La sección Planes permite consultar los planes de energía disponibles y utilizar las opciones de administración de planes que ofrece la aplicación.
Funcionamiento en segundo plano
Al cerrar la ventana principal, CoreControl se minimiza en la bandeja del sistema. El monitoreo puede continuar funcionando en segundo plano. Para cerrar completamente la aplicación, seleccioná Salir desde el menú del ícono de la bandeja.
Compilar desde el código fuente
CoreControl está desarrollado en Go y utiliza Fyne para su interfaz gráfica.
Requisitos para compilar
- Go.
- Un compilador de C compatible con Fyne.
- Git.
Compilación
Cloná el repositorio:
git clone <YOUR-REPOSITORY-URL>
cd CoreControl
Descargá las dependencias:
go mod tidy
Compilá el ejecutable para Windows desde la carpeta raíz del proyecto:
go build -ldflags="-H=windowsgui" -o dist/CoreControl.exe ./gui
El ejecutable se generará en dist/CoreControl.exe.
Tecnologías utilizadas
- Go — Lógica de la aplicación e integración con el sistema.
- Fyne — Interfaz gráfica de escritorio.
- LibreHardwareMonitor — Monitoreo de sensores del hardware.
- Windows powercfg — Administración de los planes de energía de Windows.
Estado del proyecto
CoreControl está en desarrollo activo. Las opiniones, reportes de errores y sugerencias son bienvenidos.

Si encontrás un problema, abrí un issue en GitHub e incluí información sobre tu versión de Windows, hardware y los pasos necesarios para reproducirlo.
Contribuciones
Las contribuciones y sugerencias son bienvenidas. Podés abrir un issue para conversar sobre una mejora o enviar un pull request.
Licencia
CoreControl está distribuido bajo la licencia MIT. Consultá el archivo LICENSE para conocer sus condiciones.
