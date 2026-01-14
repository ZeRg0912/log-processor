package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"
)

func main() {
	// Парсинг аргументов командной строки
	filename := flag.String("file", "testdata/logs.csv", "Path to CSV file with logs")
	minStatus := flag.Int("min-status", 400, "Minimum status code to filter (e.g., 400 for errors)")
	numWorkers := flag.Int("workers", 0, "Number of worker goroutines (0 = CPU cores, minimum 3)")
	topIPs := flag.Int("top", 5, "Number of top IPs to display")
	flag.Parse()

	// Проверка существования файла
	if _, err := os.Stat(*filename); os.IsNotExist(err) {
		log.Fatalf("File %s does not exist", *filename)
	}

	// Настройка количества воркеров (минимум 3)
	if *numWorkers == 0 {
		*numWorkers = runtime.NumCPU()
	}
	if *numWorkers < 3 {
		*numWorkers = 3
		log.Printf("Using minimum of 3 workers")
	}

	// Контекст с возможностью отмены
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigChan
		log.Println("Shutdown signal received")
		cancel()
	}()

	startTime := time.Now()

	// Pipeline
	logChan, err := readLogs(*filename)
	if err != nil {
		log.Fatalf("Failed to read logs: %v", err)
	}

	processedChan := processLogs(ctx, logChan, *numWorkers)
	
	// Статистика считается по всем обработанным записям (до фильтрации)
	stats := calculateStats(processedChan, *minStatus)
	
	// Для вывода ошибок можно использовать фильтрацию отдельно
	// Но так как статистика уже посчитана, здесь просто выводим результаты

	// Вывод результатов
	fmt.Println("\n=== LOG PROCESSING RESULTS ===")
	fmt.Printf("Processing time: %v\n", time.Since(startTime))
	fmt.Printf("Total requests processed: %d\n", stats.TotalRequests)
	fmt.Printf("Error requests (status >= %d): %d\n", *minStatus, stats.ErrorCount)

	if stats.TotalRequests > 0 {
		fmt.Printf("Average response time: %.2f ms\n", stats.AverageRespTime)
	} else {
		fmt.Println("Average response time: 0 ms")
	}

	if stats.ErrorCount > 0 {
		fmt.Printf("Average error response time (status >= %d): %.2f ms\n", *minStatus, stats.AverageErrorRespTime)
	} else {
		fmt.Printf("Average error response time (status >= %d): 0 ms (no errors)\n", *minStatus)
	}

	printTopIPs(stats.RequestsByIP, *topIPs)
	fmt.Println("=== END ===")
}
