package powermanager

import (
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

const (
	processorSubgroup = "SUB_PROCESSOR"
	minimumProcessor  = "PROCTHROTTLEMIN"
	maximumProcessor  = "PROCTHROTTLEMAX"
)

var customGUIDPattern = regexp.MustCompile(
	`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`,
)

var validCustomGUID = regexp.MustCompile(
	`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`,
)

// CreateCustomPlan duplica un plan existente y configura
// los límites del procesador con alimentación de CA.
func CreateCustomPlan(
	baseGUID string,
	name string,
	minimum int,
	maximum int,
) (PowerScheme, error) {

	baseGUID = strings.TrimSpace(baseGUID)
	name = strings.TrimSpace(name)

	// Validar antes de modificar Windows.
	if !validCustomGUID.MatchString(baseGUID) {
		return PowerScheme{},
			fmt.Errorf("GUID base inválido: %s", baseGUID)
	}

	if name == "" {
		return PowerScheme{},
			fmt.Errorf("el nombre no puede estar vacío")
	}

	if minimum < 0 || maximum > 100 ||
		minimum > maximum {

		return PowerScheme{},
			fmt.Errorf("porcentajes de procesador inválidos")
	}

	// Duplicar el plan base.
	output, err := exec.Command(
		"powercfg",
		"/duplicatescheme",
		baseGUID,
	).CombinedOutput()

	if err != nil {
		return PowerScheme{},
			fmt.Errorf(
				"error al duplicar el plan: %w: %s",
				err,
				output,
			)
	}

	// Obtener el GUID generado por Windows.
	newGUID := customGUIDPattern.FindString(
		string(output),
	)

	if newGUID == "" {
		return PowerScheme{},
			fmt.Errorf(
				"no se pudo identificar el GUID del nuevo plan: %s",
				output,
			)
	}

	// Nunca modificar ni eliminar el plan original.
	if strings.EqualFold(newGUID, baseGUID) {
		return PowerScheme{},
			fmt.Errorf(
				"el GUID generado coincide con el plan original",
			)
	}

	// Eliminar la copia si falla alguna configuración.
	rollback := func(cause error) error {

		deleteOutput, deleteErr := exec.Command(
			"powercfg",
			"/delete",
			newGUID,
		).CombinedOutput()

		if deleteErr != nil {
			return fmt.Errorf(
				"%v; no se pudo eliminar la copia %s: %w: %s",
				cause,
				newGUID,
				deleteErr,
				deleteOutput,
			)
		}

		return cause
	}

	// Cambiar el nombre de la copia.
	err = runCustomPowerCommand(
		"/changename",
		newGUID,
		name,
	)

	if err != nil {
		return PowerScheme{}, rollback(err)
	}

	// Configurar el mínimo del procesador.
	err = runCustomPowerCommand(
		"/setacvalueindex",
		newGUID,
		processorSubgroup,
		minimumProcessor,
		strconv.Itoa(minimum),
	)

	if err != nil {
		return PowerScheme{}, rollback(err)
	}

	// Configurar el máximo del procesador.
	err = runCustomPowerCommand(
		"/setacvalueindex",
		newGUID,
		processorSubgroup,
		maximumProcessor,
		strconv.Itoa(maximum),
	)

	if err != nil {
		return PowerScheme{}, rollback(err)
	}

	// Devolver el nuevo plan sin activarlo.
	return PowerScheme{
		GUID: newGUID,
		Name: name,
	}, nil
}

// runCustomPowerCommand ejecuta un comando de powercfg.
func runCustomPowerCommand(args ...string) error {

	output, err := exec.Command(
		"powercfg",
		args...,
	).CombinedOutput()

	if err != nil {
		return fmt.Errorf(
			"error al ejecutar powercfg: %w: %s",
			err,
			output,
		)
	}

	return nil
}