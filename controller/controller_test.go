package controller

import (
	"testing"

	"corecontrol/automation"
	"corecontrol/configuration"
	"corecontrol/powermanager"
	"errors"
)

const (
	normalPlan   = "normal"
	warningPlan  = "warning"
	criticalPlan = "critical"
	manualPlan   = "manual"
)

func TestHighestLevel(t *testing.T) {
	tests := []struct {
		name     string
		cpu      automation.TemperatureLevel
		gpu      automation.TemperatureLevel
		expected automation.TemperatureLevel
	}{
		{"Ambos normales", automation.LevelNormal, automation.LevelNormal, automation.LevelNormal},
		{"CPU advertencia", automation.LevelWarning, automation.LevelNormal, automation.LevelWarning},
		{"GPU advertencia", automation.LevelNormal, automation.LevelWarning, automation.LevelWarning},
		{"Ambos advertencia", automation.LevelWarning, automation.LevelWarning, automation.LevelWarning},
		{"CPU crítico", automation.LevelCritical, automation.LevelNormal, automation.LevelCritical},
		{"GPU crítico", automation.LevelNormal, automation.LevelCritical, automation.LevelCritical},
		{"Ambos críticos", automation.LevelCritical, automation.LevelCritical, automation.LevelCritical},
		{"CPU crítico GPU advertencia", automation.LevelCritical, automation.LevelWarning, automation.LevelCritical},
		{"CPU advertencia GPU crítico", automation.LevelWarning, automation.LevelCritical, automation.LevelCritical},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := highestLevel(test.cpu, test.gpu)

			if result != test.expected {
				t.Errorf(
					"Esperado: %v, obtenido: %v",
					test.expected,
					result,
				)
			}
		})
	}
}

func newTestController(
	settings configuration.AutomationConfig,
) (*Controller, *MockPowerManager) {

	config := configuration.Config{
		PowerPlans: configuration.PowerPlanConfig{
			NormalPlanGUID:   normalPlan,
			WarningPlanGUID:  warningPlan,
			CriticalPlanGUID: criticalPlan,
		},
		Automation: settings,
	}

	mock := &MockPowerManager{
		activePlan: powermanager.PowerScheme{
			GUID:   normalPlan,
			Active: true,
		},
	}

	return NewControllerWithPowerManager(config, mock), mock
}

func allAutomationEnabled() configuration.AutomationConfig {
	return configuration.AutomationConfig{
		WarningAutoSwitch:  true,
		CriticalAutoSwitch: true,
		RestoreNormalPlan:  true,
	}
}

func updateState(
	t *testing.T,
	c *Controller,
	cpu automation.TemperatureLevel,
	gpu automation.TemperatureLevel,
) {
	t.Helper()

	state := automation.ProtectionState{
		CPU: automation.ComponentProtectionState{
			Level: cpu,
		},
		GPU: automation.ComponentProtectionState{
			Level: gpu,
		},
	}

	if err := c.Update(state); err != nil {
		t.Fatalf("Error al actualizar: %v", err)
	}
}

func checkPlan(
	t *testing.T,
	mock *MockPowerManager,
	expected string,
) {
	t.Helper()

	if mock.activePlan.GUID != expected {
		t.Fatalf(
			"Plan esperado: %s, obtenido: %s",
			expected,
			mock.activePlan.GUID,
		)
	}
}

func TestControllerChangesPlans(t *testing.T) {
	c, mock := newTestController(allAutomationEnabled())

	tests := []struct {
		name         string
		level        automation.TemperatureLevel
		expectedPlan string
	}{
		{"Normal", automation.LevelNormal, normalPlan},
		{"Advertencia", automation.LevelWarning, warningPlan},
		{"Crítico", automation.LevelCritical, criticalPlan},
		{"Desciende a advertencia", automation.LevelWarning, warningPlan},
		{"Recuperación normal", automation.LevelNormal, normalPlan},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			updateState(
				t,
				c,
				test.level,
				automation.LevelNormal,
			)

			checkPlan(t, mock, test.expectedPlan)
		})
	}

	if len(mock.changes) != 4 {
		t.Errorf(
			"Se esperaban 4 cambios, hubo %d",
			len(mock.changes),
		)
	}
}

func TestControllerManualPlanChange(t *testing.T) {
	c, mock := newTestController(allAutomationEnabled())

	updateState(t, c, automation.LevelWarning, automation.LevelNormal)
	checkPlan(t, mock, warningPlan)

	// Simulación de un cambio realizado por el usuario.
	mock.activePlan.GUID = manualPlan

	updateState(t, c, automation.LevelCritical, automation.LevelNormal)
	checkPlan(t, mock, manualPlan)

	updateState(t, c, automation.LevelWarning, automation.LevelNormal)
	checkPlan(t, mock, manualPlan)

	updateState(t, c, automation.LevelCritical, automation.LevelNormal)
	checkPlan(t, mock, manualPlan)

	updateState(t, c, automation.LevelNormal, automation.LevelNormal)
	checkPlan(t, mock, manualPlan)

	updateState(t, c, automation.LevelWarning, automation.LevelNormal)
	checkPlan(t, mock, warningPlan)

	if len(mock.changes) != 2 {
		t.Errorf(
			"Se esperaban 2 cambios automáticos, hubo %d",
			len(mock.changes),
		)
	}
}

func TestControllerAutomationSettings(t *testing.T) {
	tests := []struct {
		name            string
		settings        configuration.AutomationConfig
		levels          []automation.TemperatureLevel
		expectedPlan    string
		expectedChanges int
	}{
		{
			name: "Advertencia desactivada",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  false,
				CriticalAutoSwitch: true,
				RestoreNormalPlan:  true,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelWarning,
			},
			expectedPlan:    normalPlan,
			expectedChanges: 0,
		},
		{
			name: "Crítico funciona sin advertencia",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  false,
				CriticalAutoSwitch: true,
				RestoreNormalPlan:  true,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelWarning,
				automation.LevelCritical,
			},
			expectedPlan:    criticalPlan,
			expectedChanges: 1,
		},
		{
			name: "Crítico desactivado",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  true,
				CriticalAutoSwitch: false,
				RestoreNormalPlan:  true,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelCritical,
			},
			expectedPlan:    normalPlan,
			expectedChanges: 0,
		},
		{
			name: "Advertencia funciona sin crítico",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  true,
				CriticalAutoSwitch: false,
				RestoreNormalPlan:  true,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelWarning,
				automation.LevelCritical,
			},
			expectedPlan:    warningPlan,
			expectedChanges: 1,
		},
		{
			name: "Restauración normal desactivada",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  true,
				CriticalAutoSwitch: true,
				RestoreNormalPlan:  false,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelCritical,
				automation.LevelNormal,
			},
			expectedPlan:    criticalPlan,
			expectedChanges: 1,
		},
		{
			name: "Ambas automatizaciones desactivadas",
			settings: configuration.AutomationConfig{
				WarningAutoSwitch:  false,
				CriticalAutoSwitch: false,
				RestoreNormalPlan:  true,
			},
			levels: []automation.TemperatureLevel{
				automation.LevelWarning,
				automation.LevelCritical,
				automation.LevelNormal,
			},
			expectedPlan:    normalPlan,
			expectedChanges: 0,
		},
		{
			name:     "No repetir cambios con advertencia constante",
			settings: allAutomationEnabled(),
			levels: []automation.TemperatureLevel{
				automation.LevelWarning,
				automation.LevelWarning,
				automation.LevelWarning,
			},
			expectedPlan:    warningPlan,
			expectedChanges: 1,
		},
		{
			name:     "No repetir cambios con crítico constante",
			settings: allAutomationEnabled(),
			levels: []automation.TemperatureLevel{
				automation.LevelCritical,
				automation.LevelCritical,
				automation.LevelCritical,
			},
			expectedPlan:    criticalPlan,
			expectedChanges: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c, mock := newTestController(test.settings)

			for _, level := range test.levels {
				updateState(
					t,
					c,
					level,
					automation.LevelNormal,
				)
			}

			checkPlan(t, mock, test.expectedPlan)

			if len(mock.changes) != test.expectedChanges {
				t.Errorf(
					"Se esperaban %d cambios, hubo %d",
					test.expectedChanges,
					len(mock.changes),
				)
			}
		})
	}
}

func TestControllerCPUAndGPU(t *testing.T) {
	tests := []struct {
		name            string
		cpu             automation.TemperatureLevel
		gpu             automation.TemperatureLevel
		expectedPlan    string
		expectedChanges int
	}{
		{
			"CPU normal y GPU advertencia",
			automation.LevelNormal,
			automation.LevelWarning,
			warningPlan,
			1,
		},
		{
			"CPU normal y GPU crítica",
			automation.LevelNormal,
			automation.LevelCritical,
			criticalPlan,
			1,
		},
		{
			"CPU advertencia y GPU normal",
			automation.LevelWarning,
			automation.LevelNormal,
			warningPlan,
			1,
		},
		{
			"CPU crítica y GPU normal",
			automation.LevelCritical,
			automation.LevelNormal,
			criticalPlan,
			1,
		},
		{
			"CPU advertencia y GPU crítica",
			automation.LevelWarning,
			automation.LevelCritical,
			criticalPlan,
			1,
		},
		{
			"CPU crítica y GPU advertencia",
			automation.LevelCritical,
			automation.LevelWarning,
			criticalPlan,
			1,
		},
		{
			"Ambos componentes críticos",
			automation.LevelCritical,
			automation.LevelCritical,
			criticalPlan,
			1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			c, mock := newTestController(allAutomationEnabled())

			updateState(t, c, test.cpu, test.gpu)

			checkPlan(t, mock, test.expectedPlan)

			if len(mock.changes) != test.expectedChanges {
				t.Errorf(
					"Se esperaban %d cambios, hubo %d",
					test.expectedChanges,
					len(mock.changes),
				)
			}
		})
	}
}

func TestControllerDoesNotRestoreWhileGPUIsHot(
	t *testing.T,
) {
	c, mock := newTestController(allAutomationEnabled())

	// La CPU provoca la activación del plan crítico.
	updateState(
		t,
		c,
		automation.LevelCritical,
		automation.LevelNormal,
	)
	checkPlan(t, mock, criticalPlan)

	// La CPU se recupera, pero la GPU sigue crítica.
	updateState(
		t,
		c,
		automation.LevelNormal,
		automation.LevelCritical,
	)
	checkPlan(t, mock, criticalPlan)

	// La GPU desciende a advertencia.
	updateState(
		t,
		c,
		automation.LevelNormal,
		automation.LevelWarning,
	)
	checkPlan(t, mock, warningPlan)

	// Ambos componentes se recuperan.
	updateState(
		t,
		c,
		automation.LevelNormal,
		automation.LevelNormal,
	)
	checkPlan(t, mock, normalPlan)

	if len(mock.changes) != 3 {
		t.Errorf(
			"Se esperaban 3 cambios, hubo %d",
			len(mock.changes),
		)
	}
}

func TestControllerActivePlanError(t *testing.T) {
	c, mock := newTestController(allAutomationEnabled())

	expectedError := errors.New("error al leer el plan")

	mock.getError = expectedError

	state := automation.ProtectionState{
		CPU: automation.ComponentProtectionState{
			Level: automation.LevelWarning,
		},
	}

	err := c.Update(state)

	if !errors.Is(err, expectedError) {
		t.Errorf("Se esperaba el error de lectura")
	}

	checkPlan(t, mock, normalPlan)

	if len(mock.changes) != 0 {
		t.Error("No debería haberse cambiado el plan")
	}
}

func TestControllerSetPlanError(t *testing.T) {
	c, mock := newTestController(allAutomationEnabled())

	expectedError := errors.New("error al cambiar el plan")

	mock.setError = expectedError

	state := automation.ProtectionState{
		CPU: automation.ComponentProtectionState{
			Level: automation.LevelCritical,
		},
	}

	err := c.Update(state)

	if !errors.Is(err, expectedError) {
		t.Errorf("Se esperaba el error de escritura")
	}

	checkPlan(t, mock, normalPlan)

	if len(mock.changes) != 0 {
		t.Error("Se registró un cambio que no ocurrió")
	}
}

func TestControllerRecoversFromError(t *testing.T) {
	c, mock := newTestController(allAutomationEnabled())

	mock.setError = errors.New("error temporal")

	state := automation.ProtectionState{
		CPU: automation.ComponentProtectionState{
			Level: automation.LevelCritical,
		},
	}

	err := c.Update(state)

	if err == nil {
		t.Fatal("Se esperaba un error")
	}

	checkPlan(t, mock, normalPlan)

	// Simulamos que Windows vuelve a responder.
	mock.setError = nil

	err = c.Update(state)

	if err != nil {
		t.Fatalf("No se pudo recuperar: %v", err)
	}

	checkPlan(t, mock, criticalPlan)

	if len(mock.changes) != 1 {
		t.Errorf(
			"Se esperaba un cambio, hubo %d",
			len(mock.changes),
		)
	}
}
