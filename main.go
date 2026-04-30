package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type App struct {
	store DataStore
}

type TimeFilterRequest struct {
	DataTypes []string `json:"DataTypes"`
	FromTime  string   `json:"FromTime"`
	ToTime    string   `json:"ToTime"`
}

func main() {
	store, err := LoadResources("resources")
	if err != nil {
		log.Fatalf("failed to load resources: %v", err)
	}

	app := &App{
		store: store,
	}

	http.HandleFunc("/types", app.GetTypesHandler)
	http.HandleFunc("/timefilter", app.TimeFilterHandler)

	log.Println("server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func (a *App) GetTypesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	types := make([]string, 0, len(a.store))

	for dataType := range a.store {
		types = append(types, dataType)
	}

	writeJSON(w, http.StatusOK, types)
}

func (a *App) TimeFilterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TimeFilterRequest

	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}

	fromTime, err := time.Parse("2006-01-02T15:04", req.FromTime)
	if err != nil {
		http.Error(w, "invalid FromTime", http.StatusBadRequest)
		return
	}

	toTime, err := time.Parse("2006-01-02T15:04", req.ToTime)
	if err != nil {
		http.Error(w, "invalid ToTime", http.StatusBadRequest)
		return
	}

	var results []map[string]any

	for _, dataType := range req.DataTypes {
		records, ok := a.store[dataType]
		if !ok {
			continue
		}

		for _, record := range records {
			recordTime, err := time.Parse("2006-01-02T15:04:05", record["time"])
			if err != nil {
				continue
			}

			if recordTime.Before(fromTime) || recordTime.After(toTime) {
				continue
			}

			results = append(results, buildResponseRecord(dataType, record))
		}
	}

	writeJSON(w, http.StatusOK, results)
}

func buildResponseRecord(dataType string, record Record) map[string]any {
	result := map[string]any{
		"communicationType": dataType,
	}

	for key, value := range record {
		switch key {

		case "id":
			id, err := strconv.Atoi(value)
			if err == nil {
				result["id"] = id
			} else {
				result["id"] = value
			}

		case "to", "cc", "bcc":
			if dataType == "Email" {
				result[key] = splitList(value)
			} else {
				result[key] = value
			}

		default:
			result[key] = value
		}
	}

	return result
}

func splitList(value string) []string {
	if value == "" {
		return []string{}
	}

	parts := strings.Split(value, ",")

	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}

	return parts
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	err := json.NewEncoder(w).Encode(v)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
