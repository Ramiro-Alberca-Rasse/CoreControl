package configuration

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

// Config contiene toda la configuración de CoreControl.
type Config struct {
	PowerPlans    PowerPlanConfig    `json:"power_plans"`
	Temperatures  TemperatureConfig  `json:"temperatures"`
	Automation    AutomationConfig   `json:"automation"`
	Notifications NotificationConfig `json:"notifications"`
}

// PowerPlanConfig almacena los planes de energía seleccionados.
type PowerPlanConfig struct {
	NormalPlanGUID   string `json:"normal_plan_guid"`
	WarningPlanGUID  string `json:"warning_plan_guid"`
	CriticalPlanGUID string `json:"critical_plan_guid"`
}

// TemperatureConfig contiene los umbrales independientes
// de CPU y GPU.
type TemperatureConfig struct {
	CPU TemperatureThresholds `json:"cpu"`
	GPU TemperatureThresholds `json:"gpu"`
}

// TemperatureThresholds define los límites térmicos.
type TemperatureThresholds struct {
	Warning       float64 `json:"warning"`
	WarningReset  float64 `json:"warning_reset"`
	Critical      float64 `json:"critical"`
	CriticalReset float64 `json:"critical_reset"`
}

// AutomationConfig define las acciones automáticas.
type AutomationConfig struct {
	WarningAutoSwitch  bool `json:"warning_auto_switch"`
	CriticalAutoSwitch bool `json:"critical_auto_switch"`
	RestoreNormalPlan  bool `json:"restore_normal_plan"`
}

// NotificationConfig define qué eventos se notifican.
type NotificationConfig struct {
	Warning  bool `json:"warning"`
	Critical bool `json:"critical"`
	Recovery bool `json:"recovery"`
}

// DefaultConfig devuelve la configuración inicial.
func DefaultConfig() Config {
	return Config{
		PowerPlans: PowerPlanConfig{},

		Temperatures: TemperatureConfig{
			CPU: TemperatureThresholds{
				Warning:       75,
				WarningReset:  70,
				Critical:      85,
				CriticalReset: 80,
			},
			GPU: TemperatureThresholds{
				Warning:       80,
				WarningReset:  75,
				Critical:      90,
				CriticalReset: 85,
			},
		},

		Automation: AutomationConfig{
			WarningAutoSwitch:  false,
			CriticalAutoSwitch: false,
			RestoreNormalPlan:  true,
		},

		Notifications: NotificationConfig{
			Warning:  true,
			Critical: true,
			Recovery: true,
		},
	}
}

// LoadConfig carga la configuración desde un archivo JSON.
func LoadConfig(path string) (Config, error) {
	data, err := os.ReadFile(path)

	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}

		return Config{}, fmt.Errorf(
			"no se pudo leer el archivo de configuración: %w",
			err,
		)
	}

	// Partimos de los valores predeterminados para
	// mantener compatibilidad con configuraciones antiguas.
	config := DefaultConfig()

	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, fmt.Errorf(
			"no se pudo interpretar la configuración: %w",
			err,
		)
	}

	if err := ValidateConfig(config); err != nil {
		return Config{}, err
	}

	return config, nil
}

// SaveConfig guarda la configuración en formato JSON.
func SaveConfig(path string, config Config) error {
	if err := ValidateConfig(config); err != nil {
		return err
	}

	data, err := json.MarshalIndent(
		config,
		"",
		"    ",
	)

	if err != nil {
		return fmt.Errorf(
			"no se pudo convertir la configuración a JSON: %w",
			err,
		)
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf(
			"no se pudo crear el directorio de configuración: %w",
			err,
		)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf(
			"no se pudo guardar la configuración: %w",
			err,
		)
	}

	return nil
}

// ValidateConfig comprueba que la configuración sea coherente.
func ValidateConfig(config Config) error {
	if err := validateTemperatureThresholds(
		"CPU",
		config.Temperatures.CPU,
	); err != nil {
		return err
	}

	if err := validateTemperatureThresholds(
		"GPU",
		config.Temperatures.GPU,
	); err != nil {
		return err
	}

	return nil
}

// validateTemperatureThresholds valida los umbrales de un componente.
func validateTemperatureThresholds(
	component string,
	thresholds TemperatureThresholds,
) error {

	values := []float64{
		thresholds.Warning,
		thresholds.WarningReset,
		thresholds.Critical,
		thresholds.CriticalReset,
	}

	for _, value := range values {

		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf(
				"%s: se encontró una temperatura no válida",
				component,
			)
		}

		if value < 0 || value > 150 {
			return fmt.Errorf(
				"%s: las temperaturas deben estar entre 0 y 150 °C",
				component,
			)
		}
	}

	if thresholds.Warning <= thresholds.WarningReset {
		return fmt.Errorf(
			"%s: la recuperación de advertencia debe ser inferior al umbral de advertencia",
			component,
		)
	}

	if thresholds.Critical <= thresholds.CriticalReset {
		return fmt.Errorf(
			"%s: la recuperación crítica debe ser inferior al umbral crítico",
			component,
		)
	}

	if thresholds.Critical <= thresholds.Warning {
		return fmt.Errorf(
			"%s: el umbral crítico debe ser superior al de advertencia",
			component,
		)
	}

	return nil
}
