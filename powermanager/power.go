package powermanager

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// PowerScheme representa un plan de energía de Windows.
type PowerScheme struct {
	GUID   string
	Name   string
	Active bool
}

// PowerSchemeDetails contiene información detallada
// sobre un plan de energía.
type PowerSchemeDetails struct {
	GUID        string
	Name        string
	Description string
	Settings    []PowerSetting
}

// PowerSetting representa una configuración individual
// dentro de un plan de energía.
type PowerSetting struct {
	GUID    string
	Name    string
	Alias   string
	ACValue string
	DCValue string
}

var (
	guidPattern = regexp.MustCompile(
		`(?i)[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`,
	)

	planPattern = regexp.MustCompile(
		`(?i)(?:GUID de plan de energía|Power Scheme GUID):\s*([0-9a-f-]+)\s*\((.*?)\)`,
	)

	settingPattern = regexp.MustCompile(
		`(?i)(?:GUID de configuración de energía|Power Setting GUID):\s*([0-9a-f-]+)\s*\((.*?)\)`,
	)

	aliasPattern = regexp.MustCompile(
		`(?i)(?:Alias de GUID|GUID Alias):\s*(.+)`,
	)

	acPattern = regexp.MustCompile(
		`(?i)(?:Índice de configuración de corriente alterna actual|Current AC Power Setting Index):\s*(0x[0-9a-f]+)`,
	)

	dcPattern = regexp.MustCompile(
		`(?i)(?:Índice de configuración de corriente continua actual|Current DC Power Setting Index):\s*(0x[0-9a-f]+)`,
	)

	schemeListPattern = regexp.MustCompile(
		`(?i)([0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})\s*\((.*?)\)\s*(\*)?`,
	)
)

// GetActivePowerScheme devuelve el plan de energía actualmente activo.
func GetActivePowerScheme() (PowerScheme, error) {
	cmd := exec.Command("powercfg", "/getactivescheme")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return PowerScheme{}, fmt.Errorf(
			"no se pudo obtener el plan activo: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	scheme, err := parseActivePowerScheme(string(output))
	if err != nil {
		return PowerScheme{}, err
	}

	return scheme, nil
}

// GetListPowerSchemes devuelve todos los planes de energía disponibles.
func GetListPowerSchemes() ([]PowerScheme, error) {
	cmd := exec.Command("powercfg", "/list")

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf(
			"no se pudieron obtener los planes de energía: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	schemes := parsePowerSchemes(string(output))

	if len(schemes) == 0 {
		return nil, fmt.Errorf("no se encontraron planes de energía")
	}

	return schemes, nil
}

// SetActivePowerScheme establece un plan de energía como activo.
func SetActivePowerScheme(schemeGUID string) error {
	schemeGUID = strings.TrimSpace(schemeGUID)

	if !guidPattern.MatchString(schemeGUID) {
		return fmt.Errorf("el GUID del plan de energía no es válido")
	}

	cmd := exec.Command("powercfg", "/setactive", schemeGUID)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf(
			"no se pudo activar el plan de energía: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	return nil
}

// GetPowerSchemeDetails obtiene las configuraciones de un plan de energía.
func GetPowerSchemeDetails(guid string) (PowerSchemeDetails, error) {
	guid = strings.TrimSpace(guid)

	if !guidPattern.MatchString(guid) {
		return PowerSchemeDetails{}, fmt.Errorf(
			"el GUID del plan de energía no es válido",
		)
	}

	cmd := exec.Command("powercfg", "/query", guid)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return PowerSchemeDetails{}, fmt.Errorf(
			"no se pudieron obtener los detalles del plan: %w: %s",
			err,
			strings.TrimSpace(string(output)),
		)
	}

	details, err := parsePowerSchemeDetails(string(output))
	if err != nil {
		return PowerSchemeDetails{}, err
	}

	return details, nil
}

// parseActivePowerScheme interpreta la salida de powercfg /getactivescheme.
func parseActivePowerScheme(output string) (PowerScheme, error) {
	match := planPattern.FindStringSubmatch(output)

	if len(match) < 3 {
		return PowerScheme{}, fmt.Errorf(
			"no se pudo identificar el plan de energía activo",
		)
	}

	return PowerScheme{
		GUID:   strings.TrimSpace(match[1]),
		Name:   strings.TrimSpace(match[2]),
		Active: true,
	}, nil
}

// parsePowerSchemes interpreta la salida de powercfg /list.
func parsePowerSchemes(output string) []PowerScheme {
	matches := schemeListPattern.FindAllStringSubmatch(output, -1)

	schemes := make([]PowerScheme, 0, len(matches))

	for _, match := range matches {
		if len(match) < 4 {
			continue
		}

		scheme := PowerScheme{
			GUID:   strings.TrimSpace(match[1]),
			Name:   strings.TrimSpace(match[2]),
			Active: strings.TrimSpace(match[3]) == "*",
		}

		schemes = append(schemes, scheme)
	}

	return schemes
}

// parsePowerSchemeDetails interpreta la salida de powercfg /query.
func parsePowerSchemeDetails(output string) (PowerSchemeDetails, error) {
	details := PowerSchemeDetails{
		Settings: make([]PowerSetting, 0),
	}

	// Obtener información general del plan.
	planMatch := planPattern.FindStringSubmatch(output)

	if len(planMatch) >= 3 {
		details.GUID = strings.TrimSpace(planMatch[1])
		details.Name = strings.TrimSpace(planMatch[2])
	}

	var currentSetting *PowerSetting

	// Recorremos la salida línea por línea.
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		// Encontrar el comienzo de una nueva configuración.
		settingMatch := settingPattern.FindStringSubmatch(line)

		if len(settingMatch) >= 3 {
			// Guardar la configuración anterior.
			if currentSetting != nil {
				details.Settings = append(
					details.Settings,
					*currentSetting,
				)
			}

			currentSetting = &PowerSetting{
				GUID: strings.TrimSpace(settingMatch[1]),
				Name: strings.TrimSpace(settingMatch[2]),
			}

			continue
		}

		// Ignorar información si todavía no encontramos
		// una configuración de energía.
		if currentSetting == nil {
			continue
		}

		// Obtener alias.
		if match := aliasPattern.FindStringSubmatch(line); len(match) >= 2 {
			currentSetting.Alias = strings.TrimSpace(match[1])
			continue
		}

		// Obtener valor de corriente alterna.
		if match := acPattern.FindStringSubmatch(line); len(match) >= 2 {
			currentSetting.ACValue = strings.TrimSpace(match[1])
			continue
		}

		// Obtener valor de corriente continua.
		if match := dcPattern.FindStringSubmatch(line); len(match) >= 2 {
			currentSetting.DCValue = strings.TrimSpace(match[1])
			continue
		}
	}

	// Guardar la última configuración encontrada.
	if currentSetting != nil {
		details.Settings = append(
			details.Settings,
			*currentSetting,
		)
	}

	if details.GUID == "" {
		return PowerSchemeDetails{}, fmt.Errorf(
			"no se pudo identificar el GUID del plan",
		)
	}

	return details, nil
}
