package monitoring

import (
	"encoding/json"
	"strconv"
	"strings"
)

type SensorData struct {
	Cpu   []TemperatureSensorFloat
	Gpu   []TemperatureSensorFloat
	Other []TemperatureSensorFloat
}

type TemperatureSensor struct {
	SensorId   string
	Name       string
	Value      string
	HardwareId string
}

type TemperatureSensorFloat struct {
	SensorId   string
	Name       string
	Value      float64
	HardwareId string
}

type HardwareNode struct {
	Nombre      string         `json:"Text"`
	Temperature string         `json:"Value"`
	Type        string         `json:"Type"`
	Children    []HardwareNode `json:"Children"`
	SensorId    string         `json:"SensorId"`
	HardwareId  string         `json:"HardwareId"`
}

func ParseSensorData(data []byte) (*HardwareNode, error) {
	var node HardwareNode

	err := json.Unmarshal(data, &node)
	if err != nil {
		return nil, err
	}

	return &node, nil
}

func TemperatureSensorData(node *HardwareNode) []TemperatureSensor {
	return collectTemperatureSensors(node, "")
}

func collectTemperatureSensors(node *HardwareNode, hardwareID string) []TemperatureSensor {
	var sensors []TemperatureSensor

	if node.HardwareId != "" {
		hardwareID = node.HardwareId
	}

	if node.Type == "Temperature" {
		temperatureSensor := TemperatureSensor{
			SensorId:   node.SensorId,
			Name:       node.Nombre,
			Value:      node.Temperature,
			HardwareId: hardwareID,
		}

		sensors = append(sensors, temperatureSensor)
	}

	for _, child := range node.Children {
		sensors = append(
			sensors,
			collectTemperatureSensors(&child, hardwareID)...,
		)
	}

	return sensors
}

func ClassifyTemperatureSensors(nodes []TemperatureSensor) SensorData {
	var cpu []TemperatureSensorFloat
	var gpu []TemperatureSensorFloat
	var other []TemperatureSensorFloat

	for _, sensor := range nodes {
		hardware := strings.ToLower(sensor.HardwareId + " " + sensor.SensorId)

		// limpiamos el string
		valorTexto := strings.TrimSpace(sensor.Value)
		valorTexto = strings.ReplaceAll(valorTexto, "°C", "")
		valorTexto = strings.ReplaceAll(valorTexto, "° C", "")
		valorTexto = strings.ReplaceAll(valorTexto, ",", ".")
		valorTexto = strings.TrimSpace(valorTexto)

		// Convertimos el string a float64.
		valor, err := strconv.ParseFloat(valorTexto, 64)
		if err != nil {
			continue
		}

		nuevo := TemperatureSensorFloat{
			SensorId:   sensor.SensorId,
			Name:       sensor.Name,
			Value:      valor,
			HardwareId: sensor.HardwareId,
		}

		if strings.Contains(hardware, "cpu") {
			cpu = append(cpu, nuevo)
		} else if strings.Contains(hardware, "gpu") {
			gpu = append(gpu, nuevo)
		} else {
			other = append(other, nuevo)
		}
	}

	return SensorData{
		Cpu:   cpu,
		Gpu:   gpu,
		Other: other,
	}

}
