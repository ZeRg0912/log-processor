package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"sync"
)

// LogEntry представляет запись в логе
type LogEntry struct {
	Timestamp    string
	IP           string
	Method       string
	URL          string
	StatusCode   int
	ResponseTime int
}

// Statistics представляет агрегированную статистику
type Statistics struct {
	TotalRequests         int
	ErrorCount            int
	RequestsByIP          map[string]int
	AverageRespTime       float64
	AverageErrorRespTime  float64
}

// readLogs читает CSV файл и отправляет записи в канал
func readLogs(filename string) (<-chan LogEntry, error) {
	out := make(chan LogEntry, 100)

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	go func() {
		defer close(out)
		defer file.Close()

		scanner := bufio.NewScanner(file)
		lineNumber := 0

		for scanner.Scan() {
			lineNumber++
			line := scanner.Text()

			// Пропуск заголовка
			if lineNumber == 1 && strings.Contains(strings.ToLower(line), "timestamp") {
				continue
			}

			entry, err := parseLogLine(line)
			if err != nil {
				log.Printf("Skipping invalid line %d: %v", lineNumber, err)
				continue
			}

			out <- entry
		}

		if err := scanner.Err(); err != nil {
			log.Printf("Scanner error: %v", err)
		}
	}()

	return out, nil
}

// parseLogLine парсит строку CSV
func parseLogLine(line string) (LogEntry, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 6 {
		return LogEntry{}, fmt.Errorf("invalid CSV format")
	}

	status, err := strconv.Atoi(strings.TrimSpace(parts[4]))
	if err != nil {
		return LogEntry{}, err
	}

	respTime, err := strconv.Atoi(strings.TrimSpace(parts[5]))
	if err != nil {
		return LogEntry{}, err
	}

	return LogEntry{
		Timestamp:    strings.TrimSpace(parts[0]),
		IP:           strings.TrimSpace(parts[1]),
		Method:       strings.TrimSpace(parts[2]),
		URL:          strings.TrimSpace(parts[3]),
		StatusCode:   status,
		ResponseTime: respTime,
	}, nil
}

// processLogs — worker pool с поддержкой context
func processLogs(ctx context.Context, input <-chan LogEntry, numWorkers int) <-chan LogEntry {
	output := make(chan LogEntry, 100)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for entry := range input {
				// Валидация записи
				if entry.IP == "" || entry.Method == "" || entry.URL == "" {
					continue
				}

				// Отправка в выходной канал с проверкой контекста
				select {
				case <-ctx.Done():
					return
				case output <- entry:
				}
			}
		}()
	}

	go func() {
		wg.Wait()
		close(output)
	}()

	return output
}

// filterLogs фильтрует записи по статусу
func filterLogs(input <-chan LogEntry, minStatus int) <-chan LogEntry {
	output := make(chan LogEntry, 100)

	go func() {
		defer close(output)
		for entry := range input {
			if entry.StatusCode >= minStatus {
				output <- entry
			}
		}
	}()

	return output
}

// calculateStats считает агрегированную статистику по всем записям
// minStatus используется для подсчета ошибок отдельно
func calculateStats(input <-chan LogEntry, minStatus int) Statistics {
	stats := Statistics{
		RequestsByIP: make(map[string]int),
	}

	totalRespTime := 0
	errorRespTime := 0

	for entry := range input {
		stats.TotalRequests++
		if entry.StatusCode >= minStatus {
			stats.ErrorCount++
			errorRespTime += entry.ResponseTime
		}
		stats.RequestsByIP[entry.IP]++
		totalRespTime += entry.ResponseTime
	}

	if stats.TotalRequests > 0 {
		stats.AverageRespTime = float64(totalRespTime) / float64(stats.TotalRequests)
	}

	if stats.ErrorCount > 0 {
		stats.AverageErrorRespTime = float64(errorRespTime) / float64(stats.ErrorCount)
	}

	return stats
}

// printTopIPs выводит TOP N IP адресов
func printTopIPs(requestsByIP map[string]int, n int) {
	if len(requestsByIP) == 0 {
		fmt.Println("\nNo IP addresses found")
		return
	}

	type pair struct {
		ip    string
		count int
	}

	list := make([]pair, 0, len(requestsByIP))
	for ip, count := range requestsByIP {
		list = append(list, pair{ip, count})
	}

	for i := 0; i < len(list)-1; i++ {
		for j := i + 1; j < len(list); j++ {
			if list[j].count > list[i].count {
				list[i], list[j] = list[j], list[i]
			}
		}
	}

	if n > len(list) {
		n = len(list)
	}

	fmt.Println("\nTop IP addresses:")
	for i := 0; i < n; i++ {
		fmt.Printf("%d. %s — %d requests\n", i+1, list[i].ip, list[i].count)
	}
}
