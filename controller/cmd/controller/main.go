package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/mux"
	"github.com/miekg/dns"
)

type Backend struct {
	ID       string        `json:"id"`
	Address  string        `json:"address"`
	Port     int           `json:"port"`
	Weight   int           `json:"weight"`
	Healthy  bool          `json:"healthy"`
	LastSeen time.Time     `json:"last_seen"`
	Latency  time.Duration `json:"latency"`
}

type Metrics struct {
	TotalQueries      int            `json:"total_queries"`
	BackendSelections map[string]int `json:"backend_selections"`
}

type LogEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
}

type LoadBalancer struct {
	backends []Backend
	mu       sync.RWMutex
	strategy string // "round-robin", "weighted", "latency"
	index    int
	metrics  Metrics
	logs     []LogEntry
}

func (lb *LoadBalancer) AddBackend(b Backend) {
	lb.mu.Lock()
	defer lb.mu.Unlock()
	lb.backends = append(lb.backends, b)
	lb.metrics.BackendSelections[b.ID] = 0
	lb.logs = append(lb.logs, LogEntry{Timestamp: time.Now(), Message: fmt.Sprintf("Added backend: %s", b.ID)})
	if len(lb.logs) > 100 {
		lb.logs = lb.logs[1:]
	}
}

func (lb *LoadBalancer) GetBackend() *Backend {
	lb.mu.Lock()
	defer lb.mu.Unlock()

	if len(lb.backends) == 0 {
		return nil
	}

	healthy := make([]Backend, 0)
	for _, b := range lb.backends {
		if b.Healthy {
			healthy = append(healthy, b)
		}
	}

	if len(healthy) == 0 {
		return nil
	}

	var selected *Backend
	switch lb.strategy {
	case "round-robin":
		lb.index = (lb.index + 1) % len(healthy)
		selected = &healthy[lb.index]
	case "weighted":
		totalWeight := 0
		for _, b := range healthy {
			totalWeight += b.Weight
		}
		rand := time.Now().UnixNano() % int64(totalWeight)
		for _, b := range healthy {
			rand -= int64(b.Weight)
			if rand <= 0 {
				selected = &b
				break
			}
		}
	case "latency":
		minLatency := healthy[0]
		for _, b := range healthy[1:] {
			if b.Latency < minLatency.Latency {
				minLatency = b
			}
		}
		selected = &minLatency
	default:
		selected = &healthy[0]
	}
	if selected != nil {
		lb.metrics.TotalQueries++
		lb.metrics.BackendSelections[selected.ID]++
		lb.logs = append(lb.logs, LogEntry{Timestamp: time.Now(), Message: fmt.Sprintf("Selected backend: %s using %s strategy", selected.ID, lb.strategy)})
		if len(lb.logs) > 100 {
			lb.logs = lb.logs[1:]
		}
	}
	return selected
}

func (lb *LoadBalancer) HealthCheck() {
	for {
		lb.mu.Lock()
		for i := range lb.backends {
			b := &lb.backends[i]
			start := time.Now()
			conn, err := dns.DialTimeout("udp", fmt.Sprintf("%s:%d", b.Address, b.Port), 1*time.Second)
			if err != nil {
				b.Healthy = false
				lb.logs = append(lb.logs, LogEntry{Timestamp: time.Now(), Message: fmt.Sprintf("Health check failed for backend: %s", b.ID)})
				if len(lb.logs) > 100 {
					lb.logs = lb.logs[1:]
				}
				continue
			}
			conn.Close()
			b.Latency = time.Since(start)
			b.Healthy = true
			b.LastSeen = time.Now()
			lb.logs = append(lb.logs, LogEntry{Timestamp: time.Now(), Message: fmt.Sprintf("Health check passed for backend: %s, latency: %v", b.ID, b.Latency)})
			if len(lb.logs) > 100 {
				lb.logs = lb.logs[1:]
			}
		}
		lb.mu.Unlock()
		time.Sleep(5 * time.Second)
	}
}

var lb = &LoadBalancer{
	strategy: "round-robin",
	metrics: Metrics{
		BackendSelections: make(map[string]int),
	},
	logs: []LogEntry{},
}

func addBackend(w http.ResponseWriter, r *http.Request) {
	var b Backend
	if err := json.NewDecoder(r.Body).Decode(&b); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	lb.AddBackend(b)
	w.WriteHeader(http.StatusCreated)
}

func getBackends(w http.ResponseWriter, r *http.Request) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	json.NewEncoder(w).Encode(lb.backends)
}

func setStrategy(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Strategy string `json:"strategy"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	lb.mu.Lock()
	lb.strategy = req.Strategy
	lb.logs = append(lb.logs, LogEntry{Timestamp: time.Now(), Message: fmt.Sprintf("Strategy changed to: %s", req.Strategy)})
	if len(lb.logs) > 100 {
		lb.logs = lb.logs[1:]
	}
	lb.mu.Unlock()
	w.WriteHeader(http.StatusOK)
}

func getMetrics(w http.ResponseWriter, r *http.Request) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	json.NewEncoder(w).Encode(lb.metrics)
}

func getLogs(w http.ResponseWriter, r *http.Request) {
	lb.mu.RLock()
	defer lb.mu.RUnlock()
	json.NewEncoder(w).Encode(lb.logs)
}

func cors(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		h(w, r)
	}
}

func corsOptions(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusOK)
			return
		}
		h(w, r)
	}
}

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/backends", corsOptions(addBackend)).Methods("POST", "OPTIONS")
	r.HandleFunc("/backends", cors(getBackends)).Methods("GET")
	r.HandleFunc("/strategy", corsOptions(setStrategy)).Methods("POST", "OPTIONS")
	r.HandleFunc("/metrics", cors(getMetrics)).Methods("GET")
	r.HandleFunc("/logs", cors(getLogs)).Methods("GET")

	go lb.HealthCheck()

	log.Println("Controller starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
