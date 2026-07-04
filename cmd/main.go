package main

import (
	"bufio"
	"flag"
	"log"
	"os"
	"runtime"
	"sync"

	"github.com/SybbotaS/concurrent-log-analyzer/internal/output"
	"github.com/SybbotaS/concurrent-log-analyzer/internal/parser"
	"github.com/SybbotaS/concurrent-log-analyzer/internal/stats"
)

func main() {
	filePath := flag.String("file", "sample/access.log", "path to log file")
	workersCount := flag.Int("workers", runtime.NumCPU(), "number of workers")
	flag.Parse()

	file, err := os.Open(*filePath)
	if err != nil {
		log.Fatalf("failed to open file: %v", err)
	}
	defer file.Close()

	collector := stats.NewCollector()

	linesCh := make(chan string, 100)
	var wg sync.WaitGroup

	for i := 0; i < *workersCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for line := range linesCh {
				entry, err := parser.ParseLine(line)
				if err != nil {
					continue
				}
				collector.Add(entry)
			}
		}()
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		linesCh <- scanner.Text()
	}

	close(linesCh)
	wg.Wait()

	if err := scanner.Err(); err != nil {
		log.Printf("error during scan: %v", err)
	}

	output.RenderSummary(collector)
}
