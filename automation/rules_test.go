package automation

import "testing"

func TestEvaluateTemperatures(t *testing.T) {

	rules := TemperatureRules{
		CPUWarning:       80,
		CPUWarningReset:  75,
		CPUCritical:      85,
		CPUCriticalReset: 80,

		GPUWarning:       75,
		GPUWarningReset:  70,
		GPUCritical:      80,
		GPUCriticalReset: 75,
	}

	tests := []struct {
		name string

		cpuTemperature float64
		gpuTemperature float64

		initialState  ProtectionState
		expectedState ProtectionState
	}{
		{
			name:           "Ambos componentes normales",
			cpuTemperature: 50,
			gpuTemperature: 60,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU entra en advertencia",
			cpuTemperature: 80,
			gpuTemperature: 60,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "GPU entra en advertencia",
			cpuTemperature: 60,
			gpuTemperature: 75,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelWarning,
				},
			},
		},
		{
			name:           "CPU entra directamente en crítico",
			cpuTemperature: 86,
			gpuTemperature: 60,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "GPU entra directamente en crítico",
			cpuTemperature: 60,
			gpuTemperature: 81,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},
		},
		{
			name:           "Ambos componentes críticos",
			cpuTemperature: 90,
			gpuTemperature: 85,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
				GPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},
		},
		{
			name:           "CPU mantiene advertencia por histéresis",
			cpuTemperature: 77,
			gpuTemperature: 60,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU se recupera de advertencia",
			cpuTemperature: 75,
			gpuTemperature: 60,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU mantiene estado crítico por histéresis",
			cpuTemperature: 82,
			gpuTemperature: 60,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU pasa de crítico a advertencia",
			cpuTemperature: 80,
			gpuTemperature: 60,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU se recupera completamente desde crítico",
			cpuTemperature: 70,
			gpuTemperature: 60,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelNormal,
				},
			},
		},
		{
			name:           "CPU se recupera mientras GPU permanece crítica",
			cpuTemperature: 65,
			gpuTemperature: 85,

			initialState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
				GPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelNormal,
				},
				GPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},
		},
		{
			name:           "CPU crítica y GPU en advertencia",
			cpuTemperature: 86,
			gpuTemperature: 76,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelCritical,
				},
				GPU: ComponentProtectionState{
					Level: LevelWarning,
				},
			},
		},
		{
			name:           "GPU crítica y CPU en advertencia",
			cpuTemperature: 82,
			gpuTemperature: 82,

			initialState: ProtectionState{},

			expectedState: ProtectionState{
				CPU: ComponentProtectionState{
					Level: LevelWarning,
				},
				GPU: ComponentProtectionState{
					Level: LevelCritical,
				},
			},
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			state := test.initialState

			EvaluateTemperatures(
				test.cpuTemperature,
				test.gpuTemperature,
				rules,
				&state,
			)

			if state.CPU.Level != test.expectedState.CPU.Level {
				t.Errorf(
					"Estado CPU incorrecto. Esperado: %v, obtenido: %v",
					test.expectedState.CPU.Level,
					state.CPU.Level,
				)
			}

			if state.GPU.Level != test.expectedState.GPU.Level {
				t.Errorf(
					"Estado GPU incorrecto. Esperado: %v, obtenido: %v",
					test.expectedState.GPU.Level,
					state.GPU.Level,
				)
			}
		})
	}
}
