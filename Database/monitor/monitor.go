package monitoring

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	GRPCRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "grpc_requests_total",
			Help: "Total number of gRPC requests by method",
		},
		[]string{"method"},
	)

	GRPCLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "grpc_request_latency_seconds",
			Help:    "Latency of gRPC requests",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method"},
	)
)

func InitMetricsServer(port string) {
	prometheus.MustRegister(GRPCRequests)
	prometheus.MustRegister(GRPCLatency)

	go func() {
		http.Handle("/metrics", promhttp.Handler())
		log.Printf("Prometheus metrics running at :%s/metrics", port)
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			log.Fatalf("Failed to start metrics server: %v", err)
		}
	}()
}

// Call this in each gRPC method to record metrics
func RecordRequest(method string, start time.Time) {
	GRPCRequests.WithLabelValues(method).Inc()
	GRPCLatency.WithLabelValues(method).Observe(time.Since(start).Seconds())
}
