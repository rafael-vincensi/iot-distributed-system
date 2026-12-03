package main

import (
	"encoding/json"
	"fmt"
	"iot-distributed-system/internal/models"
	"math/rand"
	"os"
	"os/signal"
	"time"
)

func main() {
	go simulateSensor("T010", "temperature", 3*time.Second)
	go simulateSensor("T011", "humidity", 4*time.Second)
	go simulateSensor("T012", "luminosity", 5*time.Second)
	go simulateSensor("T013", "motion", 6*time.Second)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)

	<-stop

	fmt.Println("Encerrando..")
}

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

func simulateSensor(id string, sensorType string, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {

		reading := generateReading(id, sensorType)

		jsonData, err := json.Marshal(reading)
		if err != nil {
			fmt.Println("Erro ao gerar json: ", err)
			continue
		}

		fmt.Printf("[%s] Leitura gerada: %s\n", id, string(jsonData))
	}
}
