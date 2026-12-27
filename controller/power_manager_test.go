package controller

import (
	"corecontrol/powermanager"
)

type MockPowerManager struct {
	activePlan powermanager.PowerScheme
	changes    []string

	getError error
	setError error
}

func (m *MockPowerManager) GetActivePowerScheme() (
	powermanager.PowerScheme,
	error,
) {
	if m.getError != nil {
		return powermanager.PowerScheme{}, m.getError
	}

	return m.activePlan, nil
}

func (m *MockPowerManager) SetActivePowerScheme(
	guid string,
) error {
	if m.setError != nil {
		return m.setError
	}

	m.activePlan = powermanager.PowerScheme{
		GUID:   guid,
		Active: true,
	}

	m.changes = append(m.changes, guid)

	return nil
}
