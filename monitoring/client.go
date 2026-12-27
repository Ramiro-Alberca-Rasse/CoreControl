package monitoring

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

const sensorDataURL = "http://localhost:8085/data.json"

// Tiempo máximo de espera para obtener los datos.
var sensorHTTPClient = &http.Client{
	Timeout: 5 * time.Second,
}

func GetSensorData() ([]byte, error) {
	return getSensorData(sensorHTTPClient, sensorDataURL)
}

// Obtiene y comprueba los datos del servidor de sensores.
func getSensorData(client *http.Client, url string) ([]byte, error) {
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf(
			"no se pudo obtener la información de los sensores: %w", err,
		)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK ||
		resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf(
			"la solicitud de datos de sensores falló: %s", resp.Status,
		)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf(
			"no se pudo leer la respuesta del servidor de sensores: %w", err,
		)
	}

	return body, nil
}
