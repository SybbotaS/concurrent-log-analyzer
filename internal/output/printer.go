package output

import (
	"fmt"
	"sort"

	"github.com/SybbotaS/concurrent-log-analyzer/internal/stats"
)

func RenderSummary(collector *stats.Collector) {
	fmt.Printf("Всего запросов: %d\n\n", collector.TotalRequests)

	fmt.Println("Методы:")
	methods := make([]string, 0, len(collector.MethodCount))
	for method := range collector.MethodCount {
		methods = append(methods, method)
	}
	sort.Strings(methods)

	for _, method := range methods {
		fmt.Printf("  %s  %d\n", method, collector.MethodCount[method])
	}

	fmt.Println("\nСтатусы:")
	statuses := make([]int, 0, len(collector.StatusCount))
	for status := range collector.StatusCount {
		statuses = append(statuses, status)
	}
	sort.Ints(statuses)

	for _, status := range statuses {
		fmt.Printf("  %d  %d\n", status, collector.StatusCount[status])
	}
	fmt.Println()
}
