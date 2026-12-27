package configuration

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"corecontrol/powermanager"
)

// ConfigureCustomPlan permite crear un plan personalizado
// y asignarlo a un estado térmico.
func ConfigureCustomPlan(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) (bool, error) {

	// Obtener los planes disponibles en Windows.
	plans, err := powermanager.GetListPowerSchemes()

	if err != nil {
		return false, fmt.Errorf(
			"no se pudieron obtener los planes: %w",
			err,
		)
	}

	if len(plans) == 0 {
		return false, fmt.Errorf(
			"no hay planes de energía disponibles",
		)
	}

	fmt.Fprintln(output)
	fmt.Fprintln(output, "===== Crear plan personalizado =====")
	fmt.Fprintln(output)

	// Mostrar los planes disponibles.
	for i, plan := range plans {

		active := ""

		if plan.Active {
			active = " (Activo)"
		}

		fmt.Fprintf(
			output,
			"%d. %s%s\n",
			i+1,
			plan.Name,
			active,
		)
	}

	// Seleccionar el plan base.
	baseIndex, err := readCustomPlanNumber(
		reader,
		output,
		"Seleccione el plan base: ",
		1,
		len(plans),
	)

	if err != nil {
		return false, err
	}

	basePlan := plans[baseIndex-1]

	// Solicitar el nombre del nuevo plan.
	var name string

	for {

		fmt.Fprint(output, "Nombre del nuevo plan: ")

		name, err = readCustomPlanLine(reader)

		if err != nil {
			return false, err
		}

		if name != "" {
			break
		}

		fmt.Fprintln(
			output,
			"El nombre no puede estar vacío.",
		)
	}

	// Solicitar el porcentaje mínimo.
	minimum, err := readCustomPlanNumber(
		reader,
		output,
		"Estado mínimo del procesador (0-100): ",
		0,
		100,
	)

	if err != nil {
		return false, err
	}

	// Solicitar el porcentaje máximo.
	maximum, err := readCustomPlanNumber(
		reader,
		output,
		"Estado máximo del procesador (0-100): ",
		minimum,
		100,
	)

	if err != nil {
		return false, err
	}

	// Crear el plan personalizado.
	plan, err := powermanager.CreateCustomPlan(
		basePlan.GUID,
		name,
		minimum,
		maximum,
	)

	if err != nil {
		return false, err
	}

	// Registrar el plan creado por CoreControl.
	err = registerCustomPlan(
		plan.GUID,
		plan.Name,
	)

	if err != nil {
		fmt.Fprintf(
			output,
			"El plan se creó, pero no se pudo registrar: %v\n",
			err,
		)
	}

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Plan creado correctamente.")
	fmt.Fprintf(output, "Nombre: %s\n", plan.Name)
	fmt.Fprintf(output, "GUID: %s\n", plan.GUID)
	fmt.Fprintf(output, "Procesador mínimo: %d%%\n", minimum)
	fmt.Fprintf(output, "Procesador máximo: %d%%\n", maximum)

	// Seleccionar el estado térmico.
	fmt.Fprintln(output)
	fmt.Fprintln(output, "¿A qué estado desea asignar el plan?")
	fmt.Fprintln(output)
	fmt.Fprintln(output, "0. No asignar")
	fmt.Fprintln(output, "1. Normal")
	fmt.Fprintln(output, "2. Alerta")
	fmt.Fprintln(output, "3. Crítico")

	option, err := readCustomPlanNumber(
		reader,
		output,
		"Seleccione una opción: ",
		0,
		3,
	)

	if err != nil {
		return false, err
	}

	// Asignar el GUID a la configuración.
	switch option {

	case 1:
		config.PowerPlans.NormalPlanGUID = plan.GUID

	case 2:
		config.PowerPlans.WarningPlanGUID = plan.GUID

	case 3:
		config.PowerPlans.CriticalPlanGUID = plan.GUID

	case 0:
		fmt.Fprintln(
			output,
			"El plan se creó sin asignarse a ningún estado.",
		)

		return false, nil
	}

	fmt.Fprintln(output)
	fmt.Fprintln(
		output,
		"Plan asignado correctamente.",
	)

	// Indicar que la configuración fue modificada.
	return true, nil
}

// readCustomPlanLine lee una línea ingresada por el usuario.
func readCustomPlanLine(
	reader *bufio.Reader,
) (string, error) {

	text, err := reader.ReadString('\n')

	if err != nil {
		return "", err
	}

	return strings.TrimSpace(text), nil
}

// readCustomPlanNumber solicita un número dentro
// de un rango determinado.
func readCustomPlanNumber(
	reader *bufio.Reader,
	output io.Writer,
	message string,
	minimum int,
	maximum int,
) (int, error) {

	for {

		fmt.Fprint(output, message)

		text, err := readCustomPlanLine(reader)

		if err != nil {
			return 0, err
		}

		value, err := strconv.Atoi(text)

		if err != nil {

			fmt.Fprintln(
				output,
				"Ingrese un número válido.",
			)

			continue
		}

		if value < minimum || value > maximum {

			fmt.Fprintf(
				output,
				"Ingrese un valor entre %d y %d.\n",
				minimum,
				maximum,
			)

			continue
		}

		return value, nil
	}
}
