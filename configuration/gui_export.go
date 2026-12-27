package configuration

// Funciones del registro de planes que usa la interfaz gráfica.

func CustomPlans() ([]CustomPlan, error) {
	r, err := loadCustomPlans()
	return r.Plans, err
}

func RegisterCustomPlan(guid, name string) error { return registerCustomPlan(guid, name) }

func UnregisterCustomPlan(guid string) error { return removeCustomPlan(guid) }
