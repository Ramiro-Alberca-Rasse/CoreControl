package configuration

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// MenuOption representa una opción del menú principal.
type MenuOption int

const (
	OptionMonitor MenuOption = iota + 1
	OptionPowerPlans
	OptionTemperatures
	OptionAutomation
	OptionNotifications
	OptionExit
	OptionCreateCustomPlan
	OptionManageCustomPlans
)

// ShowMainMenu muestra el menú principal y devuelve
// la opción seleccionada por el usuario.
func ShowMainMenu(
	reader *bufio.Reader,
	output io.Writer,
) (MenuOption, error) {

	for {

		fmt.Fprintln(output)
		fmt.Fprintln(output, "========== CORECONTROL ==========")
		fmt.Fprintln(output)
		fmt.Fprintln(output, "1. Iniciar monitoreo")
		fmt.Fprintln(output, "2. Configurar planes de energía")
		fmt.Fprintln(output, "3. Configurar temperaturas")
		fmt.Fprintln(output, "4. Configurar automatización")
		fmt.Fprintln(output, "5. Configurar notificaciones")
		fmt.Fprintln(output, "6. Salir")
		fmt.Fprintln(output, "7. Crear plan de energía personalizado")
		fmt.Fprintln(output, "8. Gestionar planes personalizados")
		fmt.Fprintln(output)

		fmt.Fprint(output, "Seleccione una opción: ")

		text, err := reader.ReadString('\n')

		if err != nil {
			return 0, err
		}

		text = strings.TrimSpace(text)

		option, err := strconv.Atoi(text)

		if err != nil ||
			option < int(OptionMonitor) ||
			option > int(OptionManageCustomPlans) {

			fmt.Fprintln(
				output,
				"Opción inválida. Intente nuevamente.",
			)

			continue
		}

		return MenuOption(option), nil
	}
}
