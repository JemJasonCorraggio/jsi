package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetTypesHandler(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("failed to load resources: %v", err)
	}

	app := &App{
		store: store,
	}

	req := httptest.NewRequest(http.MethodGet, "/types", nil)
	rec := httptest.NewRecorder()

	app.GetTypesHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var result []string

	err = json.Unmarshal(rec.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(result) != 3 {
		t.Fatalf("expected 3 types, got %d", len(result))
	}

	expected := map[string]bool{
		"Sms":         false,
		"Email":       false,
		"ChatMessage": false,
	}

	for _, v := range result {
		if _, ok := expected[v]; ok {
			expected[v] = true
		}
	}

	for k, found := range expected {
		if !found {
			t.Errorf("missing expected type: %s", k)
		}
	}
}

func TestGetTypesHandler_MethodNotAllowed(t *testing.T) {
	app := &App{
		store: DataStore{},
	}

	req := httptest.NewRequest(http.MethodPost, "/types", nil)
	rec := httptest.NewRecorder()

	app.GetTypesHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
}

func TestTimeFilterHandler(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("failed to load resources: %v", err)
	}

	app := &App{
		store: store,
	}

	reqBody := `{"DataTypes":["Sms"],"FromTime":"2021-01-01T09:00","ToTime":"2021-01-01T12:00"}`
	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	var result []map[string]any
	err = json.Unmarshal(rec.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// Should have 2 SMS records
	if len(result) != 2 {
		t.Fatalf("expected 2 records, got %d", len(result))
	}
}

func TestTimeFilterHandler_MethodNotAllowed(t *testing.T) {
	app := &App{
		store: DataStore{},
	}

	req := httptest.NewRequest(http.MethodGet, "/timefilter", nil)
	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected status 405, got %d", rec.Code)
	}
}

func TestTimeFilterHandler_MissingDataTypes(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("failed to load resources: %v", err)
	}

	app := &App{store: store}

	reqBody := `{"FromTime":"2021-01-01T09:00","ToTime":"2021-01-01T12:00"}`
	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}

	if !strings.Contains(rec.Body.String(), "DataTypes") {
		t.Errorf("expected error about DataTypes, got: %s", rec.Body.String())
	}
}

func TestTimeFilterHandler_MissingFromTime(t *testing.T) {
	app := &App{store: DataStore{}}

	reqBody := `{"DataTypes":["Sms"],"ToTime":"2021-01-01T12:00"}`
	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestTimeFilterHandler_MissingToTime(t *testing.T) {
	app := &App{store: DataStore{}}

	reqBody := `{"DataTypes":["Sms"],"FromTime":"2021-01-01T09:00"}`
	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestTimeFilterHandler_InvalidTimeFormat(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("failed to load resources: %v", err)
	}

	app := &App{store: store}

	reqBody := `{
		"DataTypes":["Sms"],
		"FromTime":"bad-time",
		"ToTime":"2021-01-01T12:00"
	}`

	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

func TestTimeFilterHandler_BoundaryInclusion(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("failed to load resources: %v", err)
	}

	app := &App{store: store}

	reqBody := `{
		"DataTypes":["Sms"],
		"FromTime":"2021-01-01T10:00",
		"ToTime":"2021-01-01T10:01"
	}`

	req := httptest.NewRequest(http.MethodPost, "/timefilter", strings.NewReader(reqBody))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()

	app.TimeFilterHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}

	var result []map[string]any
	err = json.Unmarshal(rec.Body.Bytes(), &result)
	if err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	// We expect BOTH SMS messages in range
	if len(result) != 2 {
		t.Fatalf("expected 2 records, got %d", len(result))
	}

	// Optional: sanity check ordering-independent correctness
	expectedTimes := map[string]bool{
		"2021-01-01T10:00:00": false,
		"2021-01-01T10:01:00": false,
	}

	for _, r := range result {
		timeStr, ok := r["time"].(string)
		if !ok {
			t.Errorf("missing or invalid time field")
			continue
		}
		if _, exists := expectedTimes[timeStr]; exists {
			expectedTimes[timeStr] = true
		}
	}

	for k, found := range expectedTimes {
		if !found {
			t.Errorf("missing expected record at time %s", k)
		}
	}
}
