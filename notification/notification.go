package notification

import "fmt"

func notifyWarning(component string) {

	fmt.Printf(
		"Advertencia: temperatura elevada en %s.\n",
		component,
	)
}

func notifyCritical(component string) {

	fmt.Printf(
		"Temperatura crítica en %s.\n",
		component,
	)
}

func notifyRecovery(component string) {

	fmt.Printf(
		"%s volvió a una temperatura normal.\n",
		component,
	)
}

func notifyPlanChanged(planGUID string) {

	fmt.Printf(
		"CoreControl activó el plan: %s.\n",
		planGUID,
	)
}

func notifyManualChange() {

	fmt.Println(
		"Se detectó un cambio manual de plan.",
	)

	fmt.Println(
		"Control automático suspendido.",
	)
}

func notifyControlResumed() {

	fmt.Println(
		"Control automático nuevamente habilitado.",
	)
}
