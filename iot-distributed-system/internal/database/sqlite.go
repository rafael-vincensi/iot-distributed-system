package database

import (
	"database/sql"
	"iot-distributed-system/internal/models"

	_ "modernc.org/sqlite"
)

func InitDB() (*sql.DB, error) {

	db, err := sql.Open("sqlite", "iot.db")
	if err != nil {
		return nil, err
	}

	query := `
	CREATE TABLE IF NOT EXISTS readings (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		sensor_id TEXT NOT NULL,
		type TEXT NOT NULL,
		value REAL NOT NULL,
		timestamp DATETIME NOT NULL
	);`

	_, err = db.Exec(query)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func SaveReading(db *sql.DB, reading models.Sensor) error {
	query := `INSERT INTO readings (sensor_id, type, value, timestamp) VALUES (?, ?, ?, ?)`

	_, err := db.Exec(query, reading.SensorID, reading.Type, reading.Value, reading.Timestamp)
	return err

}

func GetReadings(db *sql.DB) ([]models.Sensor, error) {
	query := `SELECT sensor_id, type, value, timestamp FROM readings ORDER BY id DESC LIMIT 100`

	rows, err := db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	readings := []models.Sensor{}

	for rows.Next() {
		var s models.Sensor
		err := rows.Scan(&s.SensorID, &s.Type, &s.Value, &s.Timestamp)
		if err != nil {
			return nil, err
		}
		readings = append(readings, s)
	}

	return readings, nil
}
