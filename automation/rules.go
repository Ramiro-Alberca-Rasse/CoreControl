package automation

// TemperatureLevel representa el nivel térmico de un componente.
type TemperatureLevel int

const (
	LevelNormal TemperatureLevel = iota
	LevelWarning
	LevelCritical
)

// ComponentProtectionState conserva el nivel de protección
// de un componente entre las lecturas.
type ComponentProtectionState struct {
	Level TemperatureLevel
}

// ProtectionState mantiene estados independientes para CPU y GPU.
type ProtectionState struct {
	CPU ComponentProtectionState
	GPU ComponentProtectionState
}

// TemperatureRules define los umbrales de CPU y GPU.
type TemperatureRules struct {
	CPUWarning       float64
	CPUWarningReset  float64
	CPUCritical      float64
	CPUCriticalReset float64

	GPUWarning       float64
	GPUWarningReset  float64
	GPUCritical      float64
	GPUCriticalReset float64
}

// EvaluateTemperatures evalúa ambos componentes de forma independiente.
func EvaluateTemperatures(
	cpuTemperature float64,
	gpuTemperature float64,
	rules TemperatureRules,
	state *ProtectionState,
) {
	state.CPU.Level = evaluateComponent(
		cpuTemperature,
		state.CPU.Level,
		rules.CPUWarning,
		rules.CPUWarningReset,
		rules.CPUCritical,
		rules.CPUCriticalReset,
	)

	state.GPU.Level = evaluateComponent(
		gpuTemperature,
		state.GPU.Level,
		rules.GPUWarning,
		rules.GPUWarningReset,
		rules.GPUCritical,
		rules.GPUCriticalReset,
	)
}

// evaluateComponent determina el nivel térmico de un componente.
func evaluateComponent(
	temperature float64,
	currentLevel TemperatureLevel,
	warning float64,
	warningReset float64,
	critical float64,
	criticalReset float64,
) TemperatureLevel {

	switch currentLevel {

	case LevelNormal:
		if temperature >= critical {
			return LevelCritical
		}

		if temperature >= warning {
			return LevelWarning
		}

	case LevelWarning:
		if temperature >= critical {
			return LevelCritical
		}

		if temperature <= warningReset {
			return LevelNormal
		}

	case LevelCritical:
		if temperature <= criticalReset {
			if temperature <= warningReset {
				return LevelNormal
			}

			return LevelWarning
		}
	}

	return currentLevel
}
