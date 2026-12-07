package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"iot-distributed-system/internal/database"
	"iot-distributed-system/internal/models"
	"log"
	"net/http"
)

func main() {
	db, err := database.InitDB()
	if err != nil {
		log.Fatal("Erro ao iniciar banco:", err)
	}
	defer db.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sensor/data", handlePostData(db))
	mux.HandleFunc("GET /api/sensor/data", handleGetData(db))
	mux.Handle("/", http.FileServer(http.Dir("web")))

	fmt.Println("API rodando em http://localhost:8080 ...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func handlePostData(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		var reading models.Sensor
		err := json.NewDecoder(r.Body).Decode(&reading)
		if err != nil {
			http.Error(w, "json invalid", http.StatusBadRequest)
			return
		}

		err = database.SaveReading(db, reading)
		if err != nil {
			http.Error(w, "Erro ao salvar no banco", http.StatusInternalServerError)
			return
		}

		fmt.Printf("Salvo no banco: [%s] %s = %.2f\n", reading.SensorID, reading.Type, reading.Value)
		w.WriteHeader(http.StatusCreated)
	}
}

func handleGetData(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		readings, err := database.GetReadings(db)
		if err != nil {
			http.Error(w, "Erro ao buscar dados", http.StatusInternalServerError)
			return
		}

		err = json.NewEncoder(w).Encode(readings)
		if err != nil {
			http.Error(w, "Erro ao criar json", http.StatusInternalServerError)
			return
		}
	}
}
