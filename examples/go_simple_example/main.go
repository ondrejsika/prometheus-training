package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Define a metric
var requestCounter = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Name: "http_requests_total",
		Help: "Total number of HTTP requests",
	},
	[]string{"path"},
)

func main() {
	// Register metrics
	prometheus.MustRegister(requestCounter)

	// Don't use r.URL.Path as a label value. Any request (e.g. a 404 from
	// a scanner) would create a new time series (unbounded cardinality).
	// Use a fixed set of label values instead.

	// Simple handler that increments counter ("/{$}" matches only "/")
	http.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		requestCounter.WithLabelValues("/").Inc()
		fmt.Fprintf(w, "Hello, Prometheus!")
	})

	// 404 Not Found for all other paths
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		requestCounter.WithLabelValues("404").Inc()
		http.NotFound(w, r)
	})

	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		// 404 Not Found for favicon.ico
		http.NotFound(w, r)
	})

	// Metrics endpoint
	http.Handle("/metrics", promhttp.Handler())

	// Start HTTP server
	port := "8000"
	if os.Getenv("PORT") != "" {
		port = os.Getenv("PORT")
	}

	fmt.Println("Starting server on 0.0.0.0:" + port + ", see  http://127.0.0.1:" + port + " or http://127.0.0.1:" + port + "/metrics")
	err := http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
