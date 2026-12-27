package configuration

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"corecontrol/powermanager"
)

// SelectPowerPlans permite seleccionar los planes
// de energía que utilizará CoreControl.
func SelectPowerPlans(
	input io.Reader,
	output io.Writer,
	plans []powermanager.PowerScheme,
	current PowerPlanConfig,
	force bool,
) (PowerPlanConfig, error) {

	if len(plans) == 0 {
		return PowerPlanConfig{},
			fmt.Errorf("no hay planes de energía disponibles")
	}

	reader := bufio.NewReader(input)

	fmt.Fprintln(output, "\nPlanes disponibles:")

	for i, plan := range plans {

		active := ""

		if plan.Active {
			active = " [ACTIVO]"
		}

		fmt.Fprintf(
			output,
			"%d. %s%s\n   GUID: %s\n",
			i+1,
			plan.Name,
			active,
			plan.GUID,
		)
	}

	normalGUID := current.NormalPlanGUID
	warningGUID := current.WarningPlanGUID
	criticalGUID := current.CriticalPlanGUID

	// Configurar plan normal.
	if force || !planExists(normalGUID, plans) {

		selected, err := selectPlan(
			"normal",
			normalGUID,
			plans,
			reader,
			output,
		)

		if err != nil {
			return PowerPlanConfig{}, err
		}

		normalGUID = selected
	}

	// Configurar plan de advertencia.
	if force || !planExists(warningGUID, plans) {

		selected, err := selectPlan(
			"de advertencia",
			warningGUID,
			plans,
			reader,
			output,
		)

		if err != nil {
			return PowerPlanConfig{}, err
		}

		warningGUID = selected
	}

	// Configurar plan crítico.
	if force || !planExists(criticalGUID, plans) {

		selected, err := selectPlan(
			"crítico",
			criticalGUID,
			plans,
			reader,
			output,
		)

		if err != nil {
			return PowerPlanConfig{}, err
		}

		criticalGUID = selected
	}

	return PowerPlanConfig{
		NormalPlanGUID:   normalGUID,
		WarningPlanGUID:  warningGUID,
		CriticalPlanGUID: criticalGUID,
	}, nil
}

// selectPlan permite seleccionar un plan
// mediante su número de posición.
func selectPlan(
	level string,
	currentGUID string,
	plans []powermanager.PowerScheme,
	reader *bufio.Reader,
	output io.Writer,
) (string, error) {

	for {

		fmt.Fprintf(
			output,
			"\nSeleccione el plan %s",
			level,
		)

		// Mostrar el plan actual si todavía existe.
		for _, plan := range plans {

			if strings.EqualFold(
				currentGUID,
				plan.GUID,
			) {

				fmt.Fprintf(
					output,
					" [%s]",
					plan.Name,
				)

				break
			}
		}

		fmt.Fprint(output, ": ")

		text, err := reader.ReadString('\n')

		if err != nil {
			return "", fmt.Errorf(
				"no se pudo leer la selección: %w",
				err,
			)
		}

		text = strings.TrimSpace(text)

		// Enter conserva el plan actual.
		if text == "" &&
			planExists(currentGUID, plans) {

			return currentGUID, nil
		}

		number, err := strconv.Atoi(text)

		if err != nil ||
			number < 1 ||
			number > len(plans) {

			fmt.Fprintln(
				output,
				"Selección inválida. Intente nuevamente.",
			)

			continue
		}

		return plans[number-1].GUID, nil
	}
}
