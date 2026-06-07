package health

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// ServiceStatus represents the health of a single endpoint.
type ServiceStatus struct {
	Name      string  `json:"name"`
	URL       string  `json:"url"`
	IsUp      bool    `json:"is_up"`
	LatencyMs float64 `json:"latency_ms"`
	LastCheck string  `json:"last_check"`
}

// Checker monitors external services.
type Checker struct {
	services []string
	statuses map[string]ServiceStatus
	mu       sync.RWMutex
	client   *http.Client
	stopChan chan struct{}
}

// NewChecker initializes a new health checker for a list of URLs.
func NewChecker(urls []string, timeout time.Duration) *Checker {
	return &Checker{
		services: urls,
		statuses: make(map[string]ServiceStatus),
		client: &http.Client{
			Timeout: timeout,
		},
		stopChan: make(chan struct{}),
	}
}

// Start begins the background polling process.
func (c *Checker) Start(interval time.Duration) {
	// Initial check
	c.pingAll()

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.pingAll()
			case <-c.stopChan:
				return
			}
		}
	}()
}

// Stop terminates the polling.
func (c *Checker) Stop() {
	close(c.stopChan)
}

func (c *Checker) pingAll() {
	var wg sync.WaitGroup
	for _, url := range c.services {
		wg.Add(1)
		go func(target string) {
			defer wg.Done()
			c.ping(target)
		}(url)
	}
	wg.Wait()
}

func (c *Checker) ping(url string) {
	start := time.Now()
	resp, err := c.client.Get(url)
	
	isUp := false
	if err == nil {
		resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			isUp = true
		}
	}
	
	latency := float64(time.Since(start).Nanoseconds()) / 1e6 // ms

	c.mu.Lock()
	c.statuses[url] = ServiceStatus{
		Name:      url, // Using URL as name for simplicity
		URL:       url,
		IsUp:      isUp,
		LatencyMs: latency,
		LastCheck: time.Now().UTC().Format(time.RFC3339),
	}
	c.mu.Unlock()
}

// ServeHTTP acts as the HTTP handler for /health
func (c *Checker) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	globalUp := true
	results := make([]ServiceStatus, 0, len(c.statuses))
	
	for _, status := range c.statuses {
		results = append(results, status)
		if !status.IsUp {
			globalUp = false
		}
	}

	response := map[string]interface{}{
		"system_up": globalUp,
		"services":  results,
	}

	w.Header().Set("Content-Type", "application/json")
	if !globalUp {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	
	json.NewEncoder(w).Encode(response)
}
