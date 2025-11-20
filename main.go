package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	// Metrics
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	}, []string{"path", "method", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_request_duration_seconds",
		Help:    "Duration of HTTP requests",
		Buckets: []float64{0.1, 0.5, 1, 2, 5},
	}, []string{"path"})

	appVersion = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "app_version",
		Help: "Application version",
		ConstLabels: map[string]string{
			"version": "1.0.0",
		},
	})

	// Build info
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type Config struct {
	Port    string `json:"port"`
	Env     string `json:"env"`
	Version string `json:"version"`
}

type HealthResponse struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Version   string    `json:"version"`
	Commit    string    `json:"commit"`
	Uptime    string    `json:"uptime"`
}

type InfoResponse struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Commit  string `json:"commit"`
	Date    string `json:"build_date"`
	Env     string `json:"environment"`
}

var (
	startTime = time.Now()
	config    Config
)

func main() {
	// Setup configuration
	config.Port = getEnv("PORT", "8080")
	config.Env = getEnv("ENV", "development")
	config.Version = version

	// Set version metric
	appVersion.Set(1.0)

	// Register routes
	http.HandleFunc("/", helloHandler)
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/info", infoHandler)
	http.HandleFunc("/api/v1/random", randomHandler)
	http.Handle("/metrics", promhttp.Handler())

	log.Printf("Starting server on :%s", config.Port)
	log.Printf("Environment: %s", config.Env)
	log.Printf("Version: %s, Commit: %s, Build Date: %s", version, commit, date)

	if err := http.ListenAndServe(":"+config.Port, nil); err != nil {
		log.Fatal(err)
	}
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	defer func() {
		duration := time.Since(start).Seconds()
		httpRequestDuration.WithLabelValues("/").Observe(duration)
		httpRequestsTotal.WithLabelValues("/", r.Method, "200").Inc()
	}()

	// Simulate some work
	time.Sleep(time.Duration(rand.Intn(100)) * time.Millisecond)

	response := map[string]string{
		"message":   "Hello from Go CI/CD Demo!",
		"timestamp": time.Now().Format(time.RFC3339),
		"version":   version,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(startTime)

	response := HealthResponse{
		Status:    "healthy",
		Timestamp: time.Now(),
		Version:   version,
		Commit:    commit,
		Uptime:    uptime.String(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	response := InfoResponse{
		Name:    "Go CI/CD Demo",
		Version: version,
		Commit:  commit,
		Date:    date,
		Env:     config.Env,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func randomHandler(w http.ResponseWriter, r *http.Request) {
	start := time.Now()

	defer func() {
		duration := time.Since(start).Seconds()
		httpRequestDuration.WithLabelValues("/api/v1/random").Observe(duration)
		httpRequestsTotal.WithLabelValues("/api/v1/random", r.Method, "200").Inc()
	}()

	// Simulate API processing
	time.Sleep(time.Duration(rand.Intn(200)) * time.Millisecond)

	response := map[string]interface{}{
		"random_number": rand.Intn(1000),
		"timestamp":     time.Now().Format(time.RFC3339),
		"success":       true,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
