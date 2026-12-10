package httpserver

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/adaptor"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "streak_http_requests_total",
		Help: "Total number of HTTP requests processed by the backend, labelled by method, route and status code.",
	}, []string{"method", "path", "status"})

	httpRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "streak_http_request_duration_seconds",
		Help:    "Latency of HTTP requests in seconds, labelled by method and route.",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "path"})
)

// metricsMiddleware records request counts and latency for every request
// handled by the Fiber app, so they can be scraped by Prometheus.
func metricsMiddleware(c *fiber.Ctx) error {
	start := time.Now()

	err := c.Next()

	path := c.Route().Path
	status := strconv.Itoa(c.Response().StatusCode())

	httpRequestsTotal.WithLabelValues(c.Method(), path, status).Inc()
	httpRequestDuration.WithLabelValues(c.Method(), path).Observe(time.Since(start).Seconds())

	return err
}

// registerMetricsRoute exposes a /metrics endpoint for Prometheus to scrape.
func registerMetricsRoute(app *fiber.App) {
	app.Get("/metrics", adaptor.HTTPHandler(promhttp.Handler()))
}
