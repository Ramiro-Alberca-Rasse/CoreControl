package notification

import (
	"corecontrol/automation"
	"corecontrol/configuration"
)

type Notifier struct {
	config configuration.NotificationConfig

	previousState automation.ProtectionState
}

func NewNotifier(
	config configuration.NotificationConfig,
) *Notifier {

	return &Notifier{
		config: config,
	}
}

// Update compara el estado térmico actual
// con el estado térmico anterior.
func (n *Notifier) Update(
	state automation.ProtectionState,
) {

	n.notifyComponent(
		"CPU",
		n.previousState.CPU.Level,
		state.CPU.Level,
	)

	n.notifyComponent(
		"GPU",
		n.previousState.GPU.Level,
		state.GPU.Level,
	)

	n.previousState = state
}

func (n *Notifier) notifyComponent(
	component string,
	previousLevel automation.TemperatureLevel,
	currentLevel automation.TemperatureLevel,
) {

	// No notificamos si el estado no cambió.
	if previousLevel == currentLevel {
		return
	}

	switch currentLevel {

	case automation.LevelNormal:

		if n.config.Recovery {

			notifyRecovery(component)
		}

	case automation.LevelWarning:

		// No notificamos el descenso
		// de Critical a Warning.
		if n.config.Warning &&
			previousLevel < currentLevel {

			notifyWarning(component)
		}

	case automation.LevelCritical:

		if n.config.Critical {

			notifyCritical(component)
		}
	}
}

// PlanChanged informa un cambio de plan
// realizado por CoreControl.
func (n *Notifier) PlanChanged(
	planGUID string,
) {

	notifyPlanChanged(planGUID)
}

// ManualChange informa un cambio manual.
func (n *Notifier) ManualChange() {

	notifyManualChange()
}

// ControlResumed informa que la automatización
// volvió a estar habilitada.
func (n *Notifier) ControlResumed() {

	notifyControlResumed()
}
