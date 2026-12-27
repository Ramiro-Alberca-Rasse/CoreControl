package controller

import "corecontrol/powermanager"

// PowerManager define las operaciones necesarias
// para administrar los planes de energía.
type PowerManager interface {
	GetActivePowerScheme() (
		powermanager.PowerScheme,
		error,
	)

	SetActivePowerScheme(
		guid string,
	) error
}

// WindowsPowerManager implementa PowerManager
// utilizando los planes de energía de Windows.
type WindowsPowerManager struct{}

// GetActivePowerScheme devuelve el plan activo.
func (w *WindowsPowerManager) GetActivePowerScheme() (
	powermanager.PowerScheme,
	error,
) {

	return powermanager.GetActivePowerScheme()
}

// SetActivePowerScheme activa el plan indicado.
func (w *WindowsPowerManager) SetActivePowerScheme(
	guid string,
) error {

	return powermanager.SetActivePowerScheme(guid)
}
