package configuration

import (
	"fmt"
	"io"
	"strings"

	"corecontrol/powermanager"
)

// ConfigurePowerPlans verifica y configura los planes de energía.
// Devuelve true si la configuración fue modificada.
func ConfigurePowerPlans(
	config *Config,
	force bool,
	input io.Reader,
	output io.Writer,
) (bool, error) {

	plans, err := powermanager.GetListPowerSchemes()

	if err != nil {
		return false, err
	}

	normalValid := planExists(
		config.PowerPlans.NormalPlanGUID,
		plans,
	)

	warningValid := planExists(
		config.PowerPlans.WarningPlanGUID,
		plans,
	)

	criticalValid := planExists(
		config.PowerPlans.CriticalPlanGUID,
		plans,
	)

	// No es necesario configurar nuevamente.
	if !force &&
		normalValid &&
		warningValid &&
		criticalValid {

		return false, nil
	}

	fmt.Fprintln(
		output,
		"\n=== Configuración de planes de energía ===",
	)

	// Seleccionamos los planes necesarios.
	powerPlans, err := SelectPowerPlans(
		input,
		output,
		plans,
		config.PowerPlans,
		force,
	)

	if err != nil {
		return false, err
	}

	// Actualizamos únicamente cuando todas las
	// selecciones fueron realizadas correctamente.
	config.PowerPlans = powerPlans

	return true, nil
}

// planExists comprueba si un GUID corresponde
// a un plan de energía disponible.
func planExists(
	guid string,
	plans []powermanager.PowerScheme,
) bool {

	if strings.TrimSpace(guid) == "" {
		return false
	}

	for _, plan := range plans {

		if strings.EqualFold(guid, plan.GUID) {
			return true
		}
	}

	return false
}
