package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"
)

var totalRequests uint64

// workHandler: 1リクエスト=1カウントして、CPU/メモリ負荷を任意で発生
func workHandler(w http.ResponseWriter, r *http.Request) {
	atomic.AddUint64(&totalRequests, 1)

	// 任意パラメータ
	//   ?cpuMs=30  => 30ms CPU負荷
	//   ?memMB=10  => 10MB 1回確保して触る
	cpuMs := parseInt(r.URL.Query().Get("cpuMs"), 0)
	memMB := parseInt(r.URL.Query().Get("memMB"), 0)

	if cpuMs > 0 {
		doCPULoad(time.Duration(cpuMs) * time.Millisecond)
	}
	if memMB > 0 {
		allocateMemoryOnce(memMB)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"ok":    true,
		"count": atomic.LoadUint64(&totalRequests),
	})
}

func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

func doCPULoad(d time.Duration) {
	deadline := time.Now().Add(d)
	var x uint64 = 1
	for time.Now().Before(deadline) {
		x = x*1664525 + 1013904223
	}
	_ = x
}

func allocateMemoryOnce(memMB int) {
	if memMB <= 0 {
		return
	}
	size := memMB * 1024 * 1024
	buf := make([]byte, size)
	for i := 0; i < len(buf); i += 4096 {
		buf[i] = 1
	}
}
