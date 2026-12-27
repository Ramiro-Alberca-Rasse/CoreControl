package powermanager

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// AvailablePlan representa un plan existente en Windows.
type AvailablePlan struct {
	GUID string
	Name string
}

// ListAvailablePlans obtiene los planes de energía.
func ListAvailablePlans() ([]AvailablePlan, error) {

	output, err := exec.Command(
		"powercfg",
		"/list",
	).CombinedOutput()

	if err != nil {
		return nil, fmt.Errorf(
			"no se pudieron obtener los planes: %w",
			err,
		)
	}

	guidPattern := regexp.MustCompile(
		`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`,
	)

	var plans []AvailablePlan

	lines := strings.Split(string(output), "\n")

	for _, line := range lines {

		location := guidPattern.FindStringIndex(line)

		if location == nil {
			continue
		}

		guid := line[location[0]:location[1]]

		name := strings.TrimSpace(
			line[location[1]:],
		)

		// Eliminar el asterisco del plan activo.
		name = strings.TrimSpace(
			strings.TrimSuffix(name, "*"),
		)

		// Eliminar los paréntesis exteriores.
		if strings.HasPrefix(name, "(") &&
			strings.HasSuffix(name, ")") {

			name = name[1 : len(name)-1]
		}

		plans = append(plans, AvailablePlan{
			GUID: guid,
			Name: name,
		})
	}

	if len(plans) == 0 {
		return nil, fmt.Errorf(
			"Windows no devolvió planes de energía",
		)
	}

	return plans, nil
}

// PlanExists verifica si un GUID pertenece
// a alguno de los planes disponibles.
func PlanExists(
	guid string,
	plans []AvailablePlan,
) bool {

	for _, plan := range plans {

		if strings.EqualFold(
			strings.TrimSpace(guid),
			plan.GUID,
		) {
			return true
		}
	}

	return false
}
