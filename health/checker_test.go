package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestChecker_PingAndServe(t *testing.T) {
	// Setup mock services
	goodServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer goodServer.Close()

	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer badServer.Close()

	urls := []string{goodServer.URL, badServer.URL}
	checker := NewChecker(urls, 2*time.Second)

	// Perform a manual ping rather than starting the background loop to avoid race issues in tests
	checker.pingAll()

	// Test the HTTP handler
	req, _ := http.NewRequest("GET", "/health", nil)
	rr := httptest.NewRecorder()
	checker.ServeHTTP(rr, req)

	// The system should be down because badServer is down
	if rr.Code != http.StatusServiceUnavailable {
		t.Errorf("Expected 503 Service Unavailable, got %v", rr.Code)
	}

	var response map[string]interface{}
	err := json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Fatalf("Failed to parse JSON: %v", err)
	}

	systemUp, ok := response["system_up"].(bool)
	if !ok || systemUp != false {
		t.Errorf("Expected system_up to be false")
	}

	services := response["services"].([]interface{})
	if len(services) != 2 {
		t.Errorf("Expected 2 services in status report, got %d", len(services))
	}
}

func TestChecker_Timeouts(t *testing.T) {
	// A server that hangs
	hangServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
	}))
	defer hangServer.Close()

	// Timeout faster than the server responds
	checker := NewChecker([]string{hangServer.URL}, 50*time.Millisecond)
	checker.pingAll()

	checker.mu.RLock()
	status := checker.statuses[hangServer.URL]
	checker.mu.RUnlock()

	if status.IsUp {
		t.Errorf("Expected service to be down due to timeout")
	}
}
