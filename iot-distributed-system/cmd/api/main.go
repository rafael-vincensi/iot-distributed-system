package main

import (
	"iot-distributed-system/internal/models"
	"math/rand"
	"time"
)

func generateReading(id, sensorType string) models.Sensor {

	var value float64

	switch sensorType {
	case "temperature":
		value = float64(15 + rand.Intn(21))

	case "humidity":
		value = float64(30 + rand.Intn(61))

	case "luminosity":
		value = float64(rand.Intn(1001))

	case "motion":
		value = float64(rand.Intn(2))
	}

	return models.Sensor{
		SensorID:  id,
		Type:      sensorType,
		Value:     value,
		Timestamp: time.Now().UTC(),
	}
}
