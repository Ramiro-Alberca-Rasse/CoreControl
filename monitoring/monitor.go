package monitoring

import (
	"context"
	"fmt"
	"time"

	"corecontrol/automation"
	"corecontrol/controller"
)

func MonitorSensors(
	ctx context.Context,
	rules automation.TemperatureRules,
	powerController *controller.Controller,
) {

	ticker := time.NewTicker(1 * time.Second)

	defer ticker.Stop()

	var state automation.ProtectionState

	for {

		select {

		case <-ctx.Done():

			fmt.Println("Monitoreo finalizado.")

			return

		case <-ticker.C:

			// Obtenemos los datos de LibreHardwareMonitor.
			data, err := GetSensorData()

			if err != nil {

				fmt.Println(
					"Error al obtener los sensores:",
					err,
				)

				continue
			}

			// Convertimos el JSON en estructuras de Go.
			hardwareData, err := ParseSensorData(data)

			if err != nil {

				fmt.Println(
					"Error al interpretar los sensores:",
					err,
				)

				continue
			}

			// Extraemos los sensores de temperatura
			// recorriendo el árbol de hardware.
			temperatureSensors :=
				TemperatureSensorData(hardwareData)

			// Clasificamos los sensores.
			sensorData :=
				ClassifyTemperatureSensors(
					temperatureSensors,
				)

			// Variables para almacenar las temperaturas máximas.
			var cpuTemperature float64
			var gpuTemperature float64

			var cpuFound bool
			var gpuFound bool

			fmt.Println("\nSensores CPU:")

			for _, sensor := range sensorData.Cpu {

				fmt.Printf(
					"%s: %.1f °C\n",
					sensor.Name,
					sensor.Value,
				)

				if !cpuFound ||
					sensor.Value > cpuTemperature {

					cpuTemperature = sensor.Value
					cpuFound = true
				}
			}

			fmt.Println("\nSensores GPU:")

			for _, sensor := range sensorData.Gpu {

				fmt.Printf(
					"%s: %.1f °C\n",
					sensor.Name,
					sensor.Value,
				)

				if !gpuFound ||
					sensor.Value > gpuTemperature {

					gpuTemperature = sensor.Value
					gpuFound = true
				}
			}

			// No evaluamos temperaturas incompletas.
			if !cpuFound || !gpuFound {

				fmt.Println(
					"No se encontraron todos los sensores necesarios.",
				)

				continue
			}

			fmt.Printf(
				"\nTemperatura máxima CPU: %.1f °C\n",
				cpuTemperature,
			)

			fmt.Printf(
				"Temperatura máxima GPU: %.1f °C\n",
				gpuTemperature,
			)

			// Evaluamos las reglas térmicas.
			automation.EvaluateTemperatures(
				cpuTemperature,
				gpuTemperature,
				rules,
				&state,
			)

			fmt.Println(
				"Estado CPU:",
				state.CPU.Level,
			)

			fmt.Println(
				"Estado GPU:",
				state.GPU.Level,
			)

			// Enviamos el estado térmico al controlador.
			err = powerController.Update(state)

			if err != nil {

				fmt.Println(
					"Error en el controlador:",
					err,
				)
			}
		}
	}
}
