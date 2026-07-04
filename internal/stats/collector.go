package stats

import (
	"sync"

	"github.com/SybbotaS/concurrent-log-analyzer/internal/models"
)

type Collector struct {
	mu            sync.Mutex
	TotalRequests int
	MethodCount   map[string]int
	StatusCount   map[int]int
}

func NewCollector() *Collector {
	return &Collector{
		MethodCount: make(map[string]int),
		StatusCount: make(map[int]int),
	}
}

func (c *Collector) Add(entry models.LogEntry) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.TotalRequests++
	c.MethodCount[entry.Method]++
	c.StatusCount[entry.Status]++
}
