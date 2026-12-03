package models

import "time"

type Sensor struct {
	SensorID  string    `json:"sensorId"`
	Type      string    `json:"type"`
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"timestamp"`
}
