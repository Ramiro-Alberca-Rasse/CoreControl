package configuration

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ConfigureTemperatures permite modificar los
// umbrales térmicos de CPU y GPU.
func ConfigureTemperatures(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) error {

	fmt.Fprintln(output, "\n=== CONFIGURACIÓN DE TEMPERATURAS ===")
	fmt.Fprintln(output, "Presione Enter para conservar el valor actual.")

	for {

		cpu, err := configureComponentTemperature(
			"CPU",
			config.Temperatures.CPU,
			reader,
			output,
		)

		if err != nil {
			return err
		}

		gpu, err := configureComponentTemperature(
			"GPU",
			config.Temperatures.GPU,
			reader,
			output,
		)

		if err != nil {
			return err
		}

		// Validamos antes de modificar la configuración.
		candidate := *config

		candidate.Temperatures.CPU = cpu
		candidate.Temperatures.GPU = gpu

		if err := ValidateConfig(candidate); err != nil {

			fmt.Fprintf(
				output,
				"\nConfiguración inválida: %v\n",
				err,
			)

			fmt.Fprintln(output, "Intente nuevamente.")

			continue
		}

		*config = candidate

		return nil
	}
}

// configureComponentTemperature configura los cuatro
// umbrales térmicos de un componente.
func configureComponentTemperature(
	component string,
	current TemperatureThresholds,
	reader *bufio.Reader,
	output io.Writer,
) (TemperatureThresholds, error) {

	fmt.Fprintf(output, "\n--- %s ---\n", component)

	warning, err := readTemperature(
		"Advertencia",
		current.Warning,
		reader,
		output,
	)

	if err != nil {
		return current, err
	}

	warningReset, err := readTemperature(
		"Recuperación de advertencia",
		current.WarningReset,
		reader,
		output,
	)

	if err != nil {
		return current, err
	}

	critical, err := readTemperature(
		"Crítica",
		current.Critical,
		reader,
		output,
	)

	if err != nil {
		return current, err
	}

	criticalReset, err := readTemperature(
		"Recuperación crítica",
		current.CriticalReset,
		reader,
		output,
	)

	if err != nil {
		return current, err
	}

	return TemperatureThresholds{
		Warning:       warning,
		WarningReset:  warningReset,
		Critical:      critical,
		CriticalReset: criticalReset,
	}, nil
}

// readTemperature lee una temperatura desde la consola.
func readTemperature(
	message string,
	current float64,
	reader *bufio.Reader,
	output io.Writer,
) (float64, error) {

	for {

		fmt.Fprintf(
			output,
			"%s [%.1f °C]: ",
			message,
			current,
		)

		text, err := reader.ReadString('\n')

		if err != nil {
			return 0, err
		}

		text = strings.TrimSpace(text)

		// Enter conserva el valor actual.
		if text == "" {
			return current, nil
		}

		// Admitimos tanto coma como punto decimal.
		text = strings.ReplaceAll(text, ",", ".")

		value, err := strconv.ParseFloat(text, 64)

		if err != nil {
			fmt.Fprintln(output, "Temperatura inválida.")
			continue
		}

		return value, nil
	}
}

// ConfigureAutomation permite modificar las
// acciones automáticas de CoreControl.
func ConfigureAutomation(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) error {

	fmt.Fprintln(output, "\n=== CONFIGURACIÓN DE AUTOMATIZACIÓN ===")

	warning, err := readBool(
		"Cambiar de plan en advertencia",
		config.Automation.WarningAutoSwitch,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	critical, err := readBool(
		"Cambiar de plan en temperatura crítica",
		config.Automation.CriticalAutoSwitch,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	restore, err := readBool(
		"Restaurar el plan normal al recuperarse",
		config.Automation.RestoreNormalPlan,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	config.Automation = AutomationConfig{
		WarningAutoSwitch:  warning,
		CriticalAutoSwitch: critical,
		RestoreNormalPlan:  restore,
	}

	return nil
}

// ConfigureNotifications permite elegir qué eventos
// térmicos generarán notificaciones.
func ConfigureNotifications(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) error {

	fmt.Fprintln(output, "\n=== CONFIGURACIÓN DE NOTIFICACIONES ===")

	warning, err := readBool(
		"Notificar advertencias",
		config.Notifications.Warning,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	critical, err := readBool(
		"Notificar temperaturas críticas",
		config.Notifications.Critical,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	recovery, err := readBool(
		"Notificar recuperación térmica",
		config.Notifications.Recovery,
		reader,
		output,
	)

	if err != nil {
		return err
	}

	config.Notifications = NotificationConfig{
		Warning:  warning,
		Critical: critical,
		Recovery: recovery,
	}

	return nil
}

// readBool permite leer una opción sí/no.
// Enter conserva el valor actual.
func readBool(
	message string,
	current bool,
	reader *bufio.Reader,
	output io.Writer,
) (bool, error) {

	for {

		currentText := "No"

		if current {
			currentText = "Sí"
		}

		fmt.Fprintf(
			output,
			"%s [Actual: %s] (s/n): ",
			message,
			currentText,
		)

		text, err := reader.ReadString('\n')

		if err != nil {
			return false, err
		}

		text = strings.ToLower(
			strings.TrimSpace(text),
		)

		switch text {

		case "":
			return current, nil

		case "s", "si", "sí":
			return true, nil

		case "n", "no":
			return false, nil

		default:
			fmt.Fprintln(
				output,
				"Ingrese s para sí o n para no.",
			)
		}
	}
}
