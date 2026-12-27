package controller

import (
	"fmt"
	"strings"

	"corecontrol/automation"
	"corecontrol/configuration"
	"corecontrol/notification"
)

type Controller struct {
	config configuration.Config

	notifier *notification.Notifier

	powerManager PowerManager

	managedPlanGUID  string
	controlSuspended bool
}

// NewController crea el controlador utilizando
// el administrador de energía real de Windows.
func NewController(
	config configuration.Config,
) *Controller {

	return NewControllerWithPowerManager(
		config,
		&WindowsPowerManager{},
	)
}

// NewControllerWithPowerManager permite crear
// un controlador con una implementación personalizada
// del administrador de energía.
func NewControllerWithPowerManager(
	config configuration.Config,
	powerManager PowerManager,
) *Controller {

	return &Controller{
		config: config,

		notifier: notification.NewNotifier(
			config.Notifications,
		),

		powerManager: powerManager,
	}
}

// Update recibe el estado térmico de los componentes
// y decide si corresponde modificar el plan de energía.
func (c *Controller) Update(
	state automation.ProtectionState,
) error {

	// Actualizamos las notificaciones térmicas.
	c.notifier.Update(state)

	level := highestLevel(
		state.CPU.Level,
		state.GPU.Level,
	)

	// Verificamos si el usuario modificó manualmente
	// un plan administrado por CoreControl.
	if c.managedPlanGUID != "" {

		manualChange, err := c.detectManualChange()

		if err != nil {
			return err
		}

		if manualChange {

			c.managedPlanGUID = ""
			c.controlSuspended = true

			c.notifier.ManualChange()
		}
	}

	// Respetamos el cambio manual del usuario
	// hasta que finalice el episodio térmico.
	if c.controlSuspended {

		if level == automation.LevelNormal {

			c.controlSuspended = false

			c.notifier.ControlResumed()
		}

		return nil
	}

	switch level {

	case automation.LevelNormal:

		return c.handleNormal()

	case automation.LevelWarning:

		return c.handleWarning()

	case automation.LevelCritical:

		return c.handleCritical()

	default:

		return fmt.Errorf(
			"nivel térmico desconocido",
		)
	}
}

// highestLevel devuelve el estado más grave
// entre la CPU y la GPU.
func highestLevel(
	cpuLevel automation.TemperatureLevel,
	gpuLevel automation.TemperatureLevel,
) automation.TemperatureLevel {

	if cpuLevel > gpuLevel {
		return cpuLevel
	}

	return gpuLevel
}

// handleNormal administra la recuperación térmica.
func (c *Controller) handleNormal() error {

	// CoreControl no realizó ningún cambio.
	if c.managedPlanGUID == "" {
		return nil
	}

	// El usuario deshabilitó la restauración automática.
	if !c.config.Automation.RestoreNormalPlan {

		c.managedPlanGUID = ""

		return nil
	}

	err := c.switchPlan(
		c.config.PowerPlans.NormalPlanGUID,
	)

	if err != nil {
		return err
	}

	// Finaliza la intervención de CoreControl.
	c.managedPlanGUID = ""

	return nil
}

// handleWarning administra el estado de advertencia.
func (c *Controller) handleWarning() error {

	if !c.config.Automation.WarningAutoSwitch {
		return nil
	}

	return c.switchPlan(
		c.config.PowerPlans.WarningPlanGUID,
	)
}

// handleCritical administra el estado crítico.
func (c *Controller) handleCritical() error {

	if !c.config.Automation.CriticalAutoSwitch {
		return nil
	}

	return c.switchPlan(
		c.config.PowerPlans.CriticalPlanGUID,
	)
}

// detectManualChange comprueba si el plan activo
// fue modificado fuera de CoreControl.
func (c *Controller) detectManualChange() (
	bool,
	error,
) {

	activePlan, err :=
		c.powerManager.GetActivePowerScheme()

	if err != nil {
		return false, err
	}

	if !strings.EqualFold(
		activePlan.GUID,
		c.managedPlanGUID,
	) {

		return true, nil
	}

	return false, nil
}

// switchPlan activa un plan de energía únicamente
// cuando resulta necesario.
func (c *Controller) switchPlan(
	targetGUID string,
) error {

	targetGUID = strings.TrimSpace(
		targetGUID,
	)

	if targetGUID == "" {

		return fmt.Errorf(
			"no se configuró el plan de energía",
		)
	}

	activePlan, err :=
		c.powerManager.GetActivePowerScheme()

	if err != nil {
		return err
	}

	// El plan deseado ya está activo.
	if strings.EqualFold(
		activePlan.GUID,
		targetGUID,
	) {

		return nil
	}

	err = c.powerManager.SetActivePowerScheme(
		targetGUID,
	)

	if err != nil {
		return err
	}

	// Registramos el plan activado por CoreControl.
	c.managedPlanGUID = targetGUID

	c.notifier.PlanChanged(targetGUID)

	return nil
}
