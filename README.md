# CoreControl

Aplicación para Windows que muestra las temperaturas de CPU y GPU y cambia el plan de energía según umbrales configurables de temperatura.

## Requisitos

- Windows 10 u 11
- [LibreHardwareMonitor](https://github.com/LibreHardwareMonitor/LibreHardwareMonitor/releases/latest)

## Configuración de LibreHardwareMonitor

1. Descomprimilo y ejecutalo como administrador.
2. Aceptá la instalación del driver PawnIO si la pide.
3. Activá `Options → Remote Web Server → Run` (puerto 8085), sin autenticación. No abras el puerto en el firewall.
4. Dejalo abierto mientras usás CoreControl.

## Compilar

Necesitás Go y un compilador de C (requisito de Fyne). Desde la carpeta de `main.go`:

```
go mod tidy
go build -ldflags "-H windowsgui" -o CoreControl.exe
```

## Uso

Abrí Ajustes, asigná los planes de cada estado, guardá y tocá **Iniciar monitoreo**.
Al cerrar la ventana queda en la bandeja del sistema; para salir, usá **Salir** en su ícono.
