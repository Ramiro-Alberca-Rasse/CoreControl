package configuration

import (
	"bufio"
	"corecontrol/powermanager"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const customPlansFile = "custom_plans.json"

// CustomPlan representa un plan personalizado registrado
// por CoreControl.
type CustomPlan struct {
	GUID string `json:"guid"`
	Name string `json:"name"`
}

// CustomPlanRegistry almacena los planes personalizados.
type CustomPlanRegistry struct {
	Plans []CustomPlan `json:"plans"`
}

// loadCustomPlans carga los planes personalizados desde disco.
func loadCustomPlans() (CustomPlanRegistry, error) {

	registry := CustomPlanRegistry{
		Plans: []CustomPlan{},
	}

	data, err := os.ReadFile(customPlansFile)

	if os.IsNotExist(err) {
		return registry, nil
	}

	if err != nil {
		return registry, err
	}

	err = json.Unmarshal(data, &registry)

	if err != nil {
		return registry, err
	}

	return registry, nil
}

// saveCustomPlans guarda los planes personalizados.
func saveCustomPlans(registry CustomPlanRegistry) error {

	data, err := json.MarshalIndent(registry, "", "    ")

	if err != nil {
		return err
	}

	temp, err := os.CreateTemp(".", "custom_plans_*.tmp")

	if err != nil {
		return err
	}

	tempName := temp.Name()

	defer os.Remove(tempName)

	_, err = temp.Write(data)

	if err != nil {
		temp.Close()
		return err
	}

	err = temp.Close()

	if err != nil {
		return err
	}

	return os.Rename(tempName, customPlansFile)
}

// registerCustomPlan registra un plan personalizado.
func registerCustomPlan(
	guid string,
	name string,
) error {

	registry, err := loadCustomPlans()

	if err != nil {
		return err
	}

	for _, plan := range registry.Plans {

		if strings.EqualFold(plan.GUID, guid) {
			return fmt.Errorf("el plan ya está registrado")
		}
	}

	registry.Plans = append(
		registry.Plans,
		CustomPlan{
			GUID: guid,
			Name: name,
		},
	)

	return saveCustomPlans(registry)
}

// removeCustomPlan elimina un plan del registro.
func removeCustomPlan(guid string) error {

	registry, err := loadCustomPlans()

	if err != nil {
		return err
	}

	for i, plan := range registry.Plans {

		if strings.EqualFold(plan.GUID, guid) {

			registry.Plans = append(
				registry.Plans[:i],
				registry.Plans[i+1:]...,
			)

			return saveCustomPlans(registry)
		}
	}

	return fmt.Errorf("plan no encontrado")
}

// readManagerInt solicita un número entero.
func readManagerInt(
	reader *bufio.Reader,
	output io.Writer,
	message string,
	min int,
	max int,
) (int, error) {

	for {

		fmt.Fprint(output, message)

		text, err := reader.ReadString('\n')

		if err != nil {
			return 0, err
		}

		text = strings.TrimSpace(text)

		value, err := strconv.Atoi(text)

		if err != nil || value < min || value > max {

			fmt.Fprintf(
				output,
				"Ingrese un valor entre %d y %d.\n",
				min,
				max,
			)

			continue
		}

		return value, nil
	}
}

// runManagerPowercfg ejecuta un comando powercfg.
func runManagerPowercfg(args ...string) error {

	command := powermanager.Command("powercfg", args...)

	output, err := command.CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"powercfg: %w\n%s",
			err,
			string(output),
		)
	}

	return nil
}

// findSystemPlan busca un plan de Windows por GUID.
func findSystemPlan(
	guid string,
) (*powermanager.PowerScheme, error) {

	plans, err := powermanager.GetListPowerSchemes()

	if err != nil {
		return nil, err
	}

	for _, plan := range plans {

		if strings.EqualFold(plan.GUID, guid) {
			return &plan, nil
		}
	}

	return nil, nil
}

// isAssigned verifica si un plan está asignado
// a alguno de los estados térmicos.
func isAssigned(
	config *Config,
	guid string,
) bool {

	return strings.EqualFold(
		config.PowerPlans.NormalPlanGUID,
		guid,
	) ||
		strings.EqualFold(
			config.PowerPlans.WarningPlanGUID,
			guid,
		) ||
		strings.EqualFold(
			config.PowerPlans.CriticalPlanGUID,
			guid,
		)
}

// selectRegisteredPlan permite seleccionar
// un plan registrado.
func selectRegisteredPlan(
	reader *bufio.Reader,
	output io.Writer,
) (*CustomPlan, error) {

	registry, err := loadCustomPlans()

	if err != nil {
		return nil, err
	}

	if len(registry.Plans) == 0 {

		fmt.Fprintln(
			output,
			"No hay planes personalizados registrados.",
		)

		return nil, nil
	}

	fmt.Fprintln(output)

	for i, plan := range registry.Plans {

		systemPlan, err := findSystemPlan(plan.GUID)

		if err != nil {
			return nil, err
		}

		status := ""

		if systemPlan == nil {
			status = " (No existe en Windows)"
		} else if systemPlan.Active {
			status = " (Activo)"
		}

		fmt.Fprintf(
			output,
			"%d. %s%s\n",
			i+1,
			plan.Name,
			status,
		)
	}

	fmt.Fprintln(output, "0. Volver")

	option, err := readManagerInt(
		reader,
		output,
		"Seleccione un plan: ",
		0,
		len(registry.Plans),
	)

	if err != nil {
		return nil, err
	}

	if option == 0 {
		return nil, nil
	}

	return &registry.Plans[option-1], nil
}

// editCustomPlan modifica los porcentajes mínimo
// y máximo del procesador.
func editCustomPlanProcessor(
	guid string,
	name string,
	reader *bufio.Reader,
	writer io.Writer,
) {
	readPercentage := func(message string) (int, bool) {
		for {
			fmt.Fprint(writer, message)

			input, err := reader.ReadString('\n')
			if err != nil {
				fmt.Fprintln(writer, "Error al leer la entrada.")
				return 0, false
			}

			input = strings.TrimSpace(input)

			value, err := strconv.Atoi(input)
			if err != nil {
				fmt.Fprintln(writer, "Ingresá un número válido.")
				continue
			}

			if value < 0 || value > 100 {
				fmt.Fprintln(
					writer,
					"El porcentaje debe estar entre 0 y 100.",
				)
				continue
			}

			return value, true
		}
	}

	applyValue := func(setting string, value int) bool {
		command := powermanager.Command(
			"powercfg",
			"/setacvalueindex",
			guid,
			"SUB_PROCESSOR",
			setting,
			strconv.Itoa(value),
		)

		output, err := command.CombinedOutput()
		if err != nil {
			fmt.Fprintf(
				writer,
				"Error al modificar el plan: %s\n",
				strings.TrimSpace(string(output)),
			)
			return false
		}

		return true
	}

	for {
		minimum, err := getProcessorPowerValue(
			guid,
			"PROCTHROTTLEMIN",
		)

		if err != nil {
			fmt.Fprintf(writer, "Error al leer el mínimo: %v\n", err)
			return
		}

		maximum, err := getProcessorPowerValue(
			guid,
			"PROCTHROTTLEMAX",
		)

		if err != nil {
			fmt.Fprintf(writer, "Error al leer el máximo: %v\n", err)
			return
		}

		fmt.Fprintln(writer)
		fmt.Fprintln(writer, "====================================")
		fmt.Fprintln(writer, "     EDITAR PLAN PERSONALIZADO")
		fmt.Fprintln(writer, "====================================")
		fmt.Fprintf(writer, "Plan: %s\n", name)
		fmt.Fprintf(writer, "Procesador mínimo actual: %d%%\n", minimum)
		fmt.Fprintf(writer, "Procesador máximo actual: %d%%\n", maximum)

		fmt.Fprintln(writer)
		fmt.Fprintln(writer, "1. Modificar mínimo")
		fmt.Fprintln(writer, "2. Modificar máximo")
		fmt.Fprintln(writer, "3. Modificar ambos")
		fmt.Fprintln(writer, "0. Volver")
		fmt.Fprint(writer, "Seleccioná una opción: ")

		option, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprintln(writer, "Error al leer la opción.")
			return
		}

		switch strings.TrimSpace(option) {

		case "1":
			newMinimum, ok := readPercentage(
				"Ingresá el nuevo mínimo: ",
			)

			if !ok {
				return
			}

			if newMinimum > maximum {
				fmt.Fprintln(
					writer,
					"El mínimo no puede superar al máximo actual.",
				)
				continue
			}

			if applyValue("PROCTHROTTLEMIN", newMinimum) {
				fmt.Fprintln(writer, "Mínimo actualizado correctamente.")
			}

		case "2":
			newMaximum, ok := readPercentage(
				"Ingresá el nuevo máximo: ",
			)

			if !ok {
				return
			}

			if newMaximum < minimum {
				fmt.Fprintln(
					writer,
					"El máximo no puede ser inferior al mínimo actual.",
				)
				continue
			}

			if applyValue("PROCTHROTTLEMAX", newMaximum) {
				fmt.Fprintln(writer, "Máximo actualizado correctamente.")
			}

		case "3":
			newMinimum, ok := readPercentage(
				"Ingresá el nuevo mínimo: ",
			)

			if !ok {
				return
			}

			newMaximum, ok := readPercentage(
				"Ingresá el nuevo máximo: ",
			)

			if !ok {
				return
			}

			if newMinimum > newMaximum {
				fmt.Fprintln(
					writer,
					"El mínimo no puede superar al máximo.",
				)
				continue
			}

			// Primero bajamos el mínimo para evitar conflictos.
			if !applyValue("PROCTHROTTLEMIN", 0) {
				continue
			}

			if !applyValue("PROCTHROTTLEMAX", newMaximum) {
				applyValue("PROCTHROTTLEMIN", minimum)
				continue
			}

			if !applyValue("PROCTHROTTLEMIN", newMinimum) {
				fmt.Fprintln(
					writer,
					"No se pudo completar la modificación.",
				)
				continue
			}

			fmt.Fprintln(writer, "Valores actualizados correctamente.")

		case "0":
			return

		default:
			fmt.Fprintln(writer, "Opción inválida.")
		}
	}
}

// deleteCustomPlan elimina un plan personalizado.
func deleteCustomPlan(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) error {

	plan, err := selectRegisteredPlan(reader, output)

	if err != nil || plan == nil {
		return err
	}

	// Protección de planes asignados.
	if isAssigned(config, plan.GUID) {

		return fmt.Errorf(
			"no se puede eliminar el plan porque está " +
				"asignado a un estado térmico",
		)
	}

	systemPlan, err := findSystemPlan(plan.GUID)

	if err != nil {
		return err
	}

	// Protección del plan activo.
	if systemPlan != nil && systemPlan.Active {

		return fmt.Errorf(
			"no se puede eliminar el plan activo",
		)
	}

	fmt.Fprintln(output)
	fmt.Fprintf(
		output,
		"¿Está seguro de eliminar '%s'? (s/n): ",
		plan.Name,
	)

	answer, err := reader.ReadString('\n')

	if err != nil {
		return err
	}

	answer = strings.ToLower(
		strings.TrimSpace(answer),
	)

	if answer != "s" && answer != "si" && answer != "sí" {

		fmt.Fprintln(output, "Operación cancelada.")

		return nil
	}

	// Solo intentamos eliminarlo de Windows
	// si todavía existe.
	if systemPlan != nil {

		err = runManagerPowercfg(
			"/delete",
			plan.GUID,
		)

		if err != nil {
			return err
		}
	}

	// Eliminamos el plan del registro.
	err = removeCustomPlan(plan.GUID)

	if err != nil {
		return fmt.Errorf(
			"el plan fue procesado, pero no se pudo "+
				"actualizar el registro: %w",
			err,
		)
	}

	fmt.Fprintln(output, "Plan eliminado correctamente.")

	return nil
}

// registerExistingPlan permite registrar un plan
// creado antes de implementar esta funcionalidad.
func registerExistingPlan(
	reader *bufio.Reader,
	output io.Writer,
) error {

	systemPlans, err := powermanager.GetListPowerSchemes()

	if err != nil {
		return err
	}

	registry, err := loadCustomPlans()

	if err != nil {
		return err
	}

	available := []powermanager.PowerScheme{}

	for _, systemPlan := range systemPlans {

		registered := false

		for _, customPlan := range registry.Plans {

			if strings.EqualFold(
				systemPlan.GUID,
				customPlan.GUID,
			) {

				registered = true
				break
			}
		}

		if !registered {

			available = append(
				available,
				systemPlan,
			)
		}
	}

	if len(available) == 0 {

		fmt.Fprintln(
			output,
			"No hay planes disponibles para registrar.",
		)

		return nil
	}

	fmt.Fprintln(output)
	fmt.Fprintln(output, "Planes disponibles:")

	for i, plan := range available {

		fmt.Fprintf(
			output,
			"%d. %s\n",
			i+1,
			plan.Name,
		)
	}

	fmt.Fprintln(output, "0. Volver")

	option, err := readManagerInt(
		reader,
		output,
		"Seleccione un plan: ",
		0,
		len(available),
	)

	if err != nil {
		return err
	}

	if option == 0 {
		return nil
	}

	plan := available[option-1]

	fmt.Fprintln(output)
	fmt.Fprintln(
		output,
		"Registre únicamente planes que haya creado usted.",
	)

	fmt.Fprintf(
		output,
		"¿Registrar '%s'? (s/n): ",
		plan.Name,
	)

	answer, err := reader.ReadString('\n')

	if err != nil {
		return err
	}

	answer = strings.ToLower(
		strings.TrimSpace(answer),
	)

	if answer != "s" && answer != "si" && answer != "sí" {

		fmt.Fprintln(output, "Operación cancelada.")

		return nil
	}

	err = registerCustomPlan(
		plan.GUID,
		plan.Name,
	)

	if err != nil {
		return err
	}

	fmt.Fprintln(output, "Plan registrado correctamente.")

	return nil
}

// ManageCustomPlans muestra el menú de gestión
// de planes personalizados.
func ManageCustomPlans(
	config *Config,
	reader *bufio.Reader,
	output io.Writer,
) error {

	for {

		fmt.Fprintln(output)
		fmt.Fprintln(
			output,
			"===== Gestión de planes personalizados =====",
		)

		fmt.Fprintln(output)
		fmt.Fprintln(output, "1. Ver planes personalizados")
		fmt.Fprintln(output, "2. Editar plan personalizado")
		fmt.Fprintln(output, "3. Eliminar plan personalizado")
		fmt.Fprintln(output, "4. Registrar plan existente")
		fmt.Fprintln(output, "5. Volver al menú principal")
		fmt.Fprintln(output)

		option, err := readManagerInt(
			reader,
			output,
			"Seleccione una opción: ",
			1,
			5,
		)

		if err != nil {
			return err
		}

		switch option {

		case 1:

			err = showCustomPlans(
				config,
				output,
			)

		case 2:
			var plan *CustomPlan
			plan, err = selectRegisteredPlan(reader, output)
			if err != nil || plan == nil {
				break
			}

			var systemPlan *powermanager.PowerScheme
			systemPlan, err = findSystemPlan(plan.GUID)
			if err != nil {
				break
			}
			if systemPlan == nil {
				err = fmt.Errorf("el plan %q ya no existe en Windows", plan.Name)
				break
			}

			editCustomPlanProcessor(plan.GUID, systemPlan.Name, reader, output)

		case 3:

			err = deleteCustomPlan(
				config,
				reader,
				output,
			)

		case 4:

			err = registerExistingPlan(
				reader,
				output,
			)

		case 5:

			return nil
		}

		if err != nil {

			fmt.Fprintln(
				output,
				"Error:",
				err,
			)
		}
	}
}

// getProcessorPowerValue obtiene un porcentaje de configuración
// del procesador para corriente alterna.
// getProcessorPowerValue obtiene el porcentaje de
// configuración del procesador para corriente alterna.
func getProcessorPowerValue(
	guid string,
	setting string,
) (int, error) {

	command := powermanager.Command(
		"powercfg",
		"/query",
		guid,
		"SUB_PROCESSOR",
		setting,
	)

	output, err := command.CombinedOutput()

	if err != nil {
		return 0, fmt.Errorf(
			"error al consultar powercfg: %w",
			err,
		)
	}

	lines := strings.Split(
		string(output),
		"\n",
	)

	hexPattern := regexp.MustCompile(
		`(?i)0x([0-9a-f]+)\s*$`,
	)

	values := []int{}

	for _, line := range lines {

		line = strings.TrimSpace(line)

		matches := hexPattern.FindStringSubmatch(line)

		if len(matches) != 2 {
			continue
		}

		value, err := strconv.ParseInt(
			matches[1],
			16,
			32,
		)

		if err != nil {
			continue
		}

		values = append(values, int(value))
	}

	// Los dos últimos valores de powercfg corresponden
	// a corriente alterna y corriente continua.
	if len(values) < 2 {

		return 0, fmt.Errorf(
			"no se encontraron los valores del procesador",
		)
	}

	// Penúltimo valor: corriente alterna.
	// Último valor: corriente continua (batería).
	acValue := values[len(values)-2]

	if acValue < 0 || acValue > 100 {

		return 0, fmt.Errorf(
			"porcentaje inválido: %d",
			acValue,
		)
	}

	return acValue, nil
}

// getPlanAssignment devuelve los estados térmicos
// a los que está asignado un plan.
func getPlanAssignment(
	config *Config,
	guid string,
) string {

	assignments := []string{}

	if strings.EqualFold(
		config.PowerPlans.NormalPlanGUID,
		guid,
	) {
		assignments = append(assignments, "Normal")
	}

	if strings.EqualFold(
		config.PowerPlans.WarningPlanGUID,
		guid,
	) {
		assignments = append(assignments, "Alerta")
	}

	if strings.EqualFold(
		config.PowerPlans.CriticalPlanGUID,
		guid,
	) {
		assignments = append(assignments, "Crítico")
	}

	if len(assignments) == 0 {
		return "Ninguno"
	}

	return strings.Join(assignments, ", ")
}

// showCustomPlans muestra la información completa
// de los planes personalizados registrados.
func showCustomPlans(
	config *Config,
	output io.Writer,
) error {

	registry, err := loadCustomPlans()

	if err != nil {
		return err
	}

	if len(registry.Plans) == 0 {

		fmt.Fprintln(output)
		fmt.Fprintln(
			output,
			"No hay planes personalizados registrados.",
		)

		return nil
	}

	for i, registeredPlan := range registry.Plans {

		fmt.Fprintln(output)
		fmt.Fprintln(
			output,
			"----------------------------------------",
		)

		systemPlan, err := findSystemPlan(
			registeredPlan.GUID,
		)

		if err != nil {
			return err
		}

		name := registeredPlan.Name

		if systemPlan != nil {
			name = systemPlan.Name
		}

		fmt.Fprintf(
			output,
			"Plan %d: %s\n",
			i+1,
			name,
		)

		fmt.Fprintf(
			output,
			"GUID: %s\n",
			registeredPlan.GUID,
		)

		assignment := getPlanAssignment(
			config,
			registeredPlan.GUID,
		)

		fmt.Fprintf(
			output,
			"Asignado a: %s\n",
			assignment,
		)

		// Si fue eliminado desde Windows,
		// no intentamos consultar sus valores.
		if systemPlan == nil {

			fmt.Fprintln(
				output,
				"Estado: No existe en Windows",
			)

			continue
		}

		if systemPlan.Active {

			fmt.Fprintln(output, "Estado: Activo")

		} else {

			fmt.Fprintln(output, "Estado: Inactivo")
		}

		minimum, err := getProcessorPowerValue(
			registeredPlan.GUID,
			"PROCTHROTTLEMIN",
		)

		if err != nil {

			fmt.Fprintf(
				output,
				"Procesador mínimo: No disponible (%v)\n",
				err,
			)

		} else {

			fmt.Fprintf(
				output,
				"Procesador mínimo: %d%%\n",
				minimum,
			)
		}

		maximum, err := getProcessorPowerValue(
			registeredPlan.GUID,
			"PROCTHROTTLEMAX",
		)

		if err != nil {

			fmt.Fprintf(
				output,
				"Procesador máximo: No disponible (%v)\n",
				err,
			)

		} else {

			fmt.Fprintf(
				output,
				"Procesador máximo: %d%%\n",
				maximum,
			)
		}
	}

	fmt.Fprintln(
		output,
		"----------------------------------------",
	)

	return nil
}
