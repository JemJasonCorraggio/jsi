package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestLoadResources(t *testing.T) {
	store, err := LoadResources("resources")
	if err != nil {
		t.Fatalf("LoadResources returned error: %v", err)
	}

	if len(store) != 3 {
		t.Fatalf("expected 3 data types, got %d", len(store))
	}

	if _, ok := store["Sms"]; !ok {
		t.Errorf("expected sms type")
	}

	if _, ok := store["Email"]; !ok {
		t.Errorf("expected emails type")
	}

	if _, ok := store["ChatMessage"]; !ok {
		t.Errorf("expected chats type")
	}
}

func TestParseFile_SMS(t *testing.T) {
	filePath := filepath.Join("resources", "Sms.txt")

	records, err := ParseFile(filePath, 0)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

	if records[0]["id"] != "0" {
		t.Errorf("unexpected ID value: %s", records[0]["id"])
	}

	if records[1]["id"] != "1" {
		t.Errorf("unexpected ID value: %s", records[1]["id"])
	}

	if _, err := time.Parse("2006-01-02T15:04:05", records[0]["time"]); err != nil {
		t.Errorf("invalid timestamp format: %v", err)
	}

	if records[0]["from"] != "6135556666" {
		t.Errorf("unexpected From value: %s", records[0]["from"])
	}

	if records[0]["to"] != "6135557777" {
		t.Errorf("unexpected To value: %s", records[0]["to"])
	}

	if records[0]["text"] != "Hello how are you?" {
		t.Errorf("unexpected Text value: %s", records[0]["text"])
	}
}

func TestParseFile_Emails(t *testing.T) {
	filePath := filepath.Join("resources", "Emails.txt")

	records, err := ParseFile(filePath, 0)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

		if records[0]["id"] != "0" {
		t.Errorf("unexpected ID value: %s", records[0]["id"])
	}

	if records[1]["id"] != "1" {
		t.Errorf("unexpected ID value: %s", records[1]["id"])
	}

	if _, err := time.Parse("2006-01-02T15:04:05", records[0]["time"]); err != nil {
		t.Errorf("invalid timestamp format: %v", err)
	}

	if records[0]["subject"] != "Hello" {
		t.Errorf("unexpected Subject value: %s", records[0]["subject"])
	}

	if records[1]["from"] != "bob@email.com" {
		t.Errorf("unexpected From value: %s", records[1]["from"])
	}
}

func TestParseFile_Chats(t *testing.T) {
	filePath := filepath.Join("resources", "Chats.txt")

	records, err := ParseFile(filePath, 0)
	if err != nil {
		t.Fatalf("ParseFile returned error: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("expected 2 records, got %d", len(records))
	}

		if records[0]["id"] != "0" {
		t.Errorf("unexpected ID value: %s", records[0]["id"])
	}

	if records[1]["id"] != "1" {
		t.Errorf("unexpected ID value: %s", records[1]["id"])
	}

	if _, err := time.Parse("2006-01-02T15:04:05", records[0]["time"]); err != nil {
		t.Errorf("invalid timestamp format: %v", err)
	}

	if records[0]["application"] != "Facebook" {
		t.Errorf("unexpected Application value: %s", records[0]["application"])
	}

	if records[1]["text"] != "Let's go see a movie in the weekend?!" {
		t.Errorf("unexpected Text value: %s", records[1]["text"])
	}
}