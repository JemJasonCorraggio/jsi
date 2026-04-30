package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Record map[string]string

type DataStore map[string][]Record

var typeMap = map[string]string{
	"sms":    "Sms",
	"emails": "Email",
	"chats":  "ChatMessage",
}

func LoadResources(dir string) (DataStore, error) {
	store := make(DataStore)
	nextID := 0

	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		path := filepath.Join(dir, file.Name())

		dataType := strings.ToLower(
			strings.TrimSuffix(file.Name(), filepath.Ext(file.Name())),
		)

		if mappedType, exists := typeMap[dataType]; exists {
			dataType = mappedType
		}

		records, err := ParseFile(path, nextID)
		if err != nil {
			return nil, err
		}

		nextID += len(records)
		store[dataType] = records
	}

	return store, nil
}

func ParseFile(path string, startingID int) ([]Record, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)

	if !scanner.Scan() {
		return []Record{}, nil
	}

	headersLine := scanner.Text()

	// Remove UTF-8 BOM if present
	headersLine = strings.TrimPrefix(headersLine, "\xef\xbb\xbf")

	rawHeaders := strings.Split(headersLine, "|")
	headers := make([]string, len(rawHeaders))

	for i, h := range rawHeaders {
		headers[i] = strings.ToLower(strings.TrimSpace(h))
	}

	var records []Record
	id := startingID

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Split(line, "|")

		record := Record{}
		record["id"] = strconv.Itoa(id)

		for i, h := range headers {
			value := ""

			if i < len(fields) {
				value = strings.TrimSpace(fields[i])
			}

			if h == "datetime" {
				value = normalizeTime(value)
				record["time"] = value
			} else {
				record[h] = value
			}
		}

		records = append(records, record)
		id++
	}

	return records, scanner.Err()
}

func normalizeTime(value string) string {
	if value == "" {
		return ""
	}

	t, err := time.Parse("1-1-2006 15:04", value)
	if err != nil {
		return value
	}

	return t.Format("2006-01-02T15:04:05")
}
