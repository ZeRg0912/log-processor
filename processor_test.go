package main

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestParseLogLine(t *testing.T) {
	validLine := "2024-01-15 10:30:00,192.168.1.100,GET,/api/users,200,150"
	entry, err := parseLogLine(validLine)
	if err != nil {
		t.Errorf("parseLogLine failed: %v", err)
	}
	if entry.IP != "192.168.1.100" || entry.StatusCode != 200 || entry.ResponseTime != 150 {
		t.Errorf("parseLogLine returned incorrect values: %+v", entry)
	}
}

func TestReadLogs(t *testing.T) {
	// Создаем временный CSV файл
	content := `timestamp,ip,method,url,status,response_time
2024-01-15 10:30:00,192.168.1.100,GET,/api/users,200,150
2024-01-15 10:30:01,192.168.1.101,POST,/api/users,404,200`

	tmpfile, err := os.CreateTemp("", "test*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	// Тестируем чтение
	ch, err := readLogs(tmpfile.Name())
	if err != nil {
		t.Fatal(err)
	}

	count := 0
	for range ch {
		count++
	}

	if count != 2 {
		t.Errorf("Expected 2 log entries, got %d", count)
	}
}

func TestFilterLogs(t *testing.T) {
	input := make(chan LogEntry, 3)
	input <- LogEntry{StatusCode: 200, IP: "192.168.1.1", ResponseTime: 100}
	input <- LogEntry{StatusCode: 404, IP: "192.168.1.2", ResponseTime: 200}
	input <- LogEntry{StatusCode: 500, IP: "192.168.1.3", ResponseTime: 300}
	close(input)

	output := filterLogs(input, 400)

	count := 0
	for range output {
		count++
	}

	if count != 2 {
		t.Errorf("Expected 2 filtered entries, got %d", count)
	}
}

func TestCalculateStats(t *testing.T) {
	input := make(chan LogEntry, 4)
	input <- LogEntry{StatusCode: 200, IP: "192.168.1.1", ResponseTime: 100}
	input <- LogEntry{StatusCode: 404, IP: "192.168.1.1", ResponseTime: 200}
	input <- LogEntry{StatusCode: 500, IP: "192.168.1.2", ResponseTime: 300}
	input <- LogEntry{StatusCode: 403, IP: "192.168.1.3", ResponseTime: 400}
	close(input)

	stats := calculateStats(input, 400)

	if stats.TotalRequests != 4 {
		t.Errorf("Expected 4 total requests, got %d", stats.TotalRequests)
	}
	if stats.ErrorCount != 3 {
		t.Errorf("Expected 3 errors, got %d", stats.ErrorCount)
	}
	if stats.RequestsByIP["192.168.1.1"] != 2 {
		t.Errorf("Expected 2 requests from 192.168.1.1, got %d", stats.RequestsByIP["192.168.1.1"])
	}
	if stats.AverageRespTime != 250.0 {
		t.Errorf("Expected average response time 250.0, got %.2f", stats.AverageRespTime)
	}
	// Проверка среднего времени ответа ошибок: (200 + 300 + 400) / 3 = 300.0
	if stats.AverageErrorRespTime != 300.0 {
		t.Errorf("Expected average error response time 300.0, got %.2f", stats.AverageErrorRespTime)
	}
}

func TestProcessLogsWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	input := make(chan LogEntry, 5)
	for i := 0; i < 5; i++ {
		input <- LogEntry{
			StatusCode:   200 + i,
			IP:           "192.168.1.1",
			Method:       "GET",
			URL:          "/api/test",
			ResponseTime: 100,
		}
	}
	close(input)

	output := processLogs(ctx, input, 2)

	count := 0
	for range output {
		count++
	}

	if count != 5 {
		t.Errorf("Expected 5 processed entries, got %d", count)
	}
}
