package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

const (
	metricTypeRPS = "custom.googleapis.com/load-target/rps"
	exportEvery   = 10 * time.Second
)

func main() {
	projectID := os.Getenv("GCP_PROJECT")
	if projectID == "" {
		log.Fatal("missing env: GCP_PROJECT")
	}

	ctx := context.Background()

	exp, err := NewMetricExporter(ctx, projectID, metricTypeRPS)
	if err != nil {
		log.Fatalf("NewMetricExporter failed: %v", err)
	}
	defer func() { _ = exp.Close() }()

	// RPS計算用（前回総数）
	var last uint64 = atomic.LoadUint64(&totalRequests)
	lastAt := time.Now()

	go func() {
		t := time.NewTicker(exportEvery)
		defer t.Stop()

		for range t.C {
			now := time.Now()
			cur := atomic.LoadUint64(&totalRequests)

			delta := float64(cur - last)
			elapsed := now.Sub(lastAt).Seconds()
			if elapsed <= 0 {
				continue
			}
			rps := delta / elapsed

			last = cur
			lastAt = now

			if err := exp.ExportRPSGauge(ctx, rps); err != nil {
				log.Printf("[WARN] ExportRPSGauge failed: %v", err)
			} else {
				log.Printf("[INFO] exported rps=%.2f", rps)
			}
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/work", workHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })

	addr := ":8080"
	log.Printf("HTTP server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
