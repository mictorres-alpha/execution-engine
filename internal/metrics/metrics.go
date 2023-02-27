package metrics

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

type Metrics struct {
	ordersTotal     atomic.Int64
	ordersSuccess   atomic.Int64
	ordersFailed    atomic.Int64
	latencies       []time.Duration
	gasPrices       []float64
	mu              sync.Mutex
	startTime       time.Time
}

func New() *Metrics {
	return &Metrics{
		startTime: time.Now(),
	}
}

func (m *Metrics) RecordOrder() {
	m.ordersTotal.Add(1)
}

func (m *Metrics) RecordSuccess(latency time.Duration) {
	m.ordersSuccess.Add(1)
	m.mu.Lock()
	m.latencies = append(m.latencies, latency)
	if len(m.latencies) > 10000 {
		m.latencies = m.latencies[len(m.latencies)-10000:]
	}
	m.mu.Unlock()
}

func (m *Metrics) RecordFailure() {
	m.ordersFailed.Add(1)
}

func (m *Metrics) RecordGasPrice(gwei float64) {
	m.mu.Lock()
	m.gasPrices = append(m.gasPrices, gwei)
	if len(m.gasPrices) > 10000 {
		m.gasPrices = m.gasPrices[len(m.gasPrices)-10000:]
	}
	m.mu.Unlock()
}

func (m *Metrics) AvgLatency() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.latencies) == 0 {
		return 0
	}
	var total time.Duration
	for _, l := range m.latencies {
		total += l
	}
	return total / time.Duration(len(m.latencies))
}

func (m *Metrics) P99Latency() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.latencies) == 0 {
		return 0
	}
	sorted := make([]time.Duration, len(m.latencies))
	copy(sorted, m.latencies)
	for i := range sorted {
		for j := i + 1; j < len(sorted); j++ {
			if sorted[j] < sorted[i] {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}
	idx := int(float64(len(sorted)) * 0.99)
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func (m *Metrics) AvgGasPrice() float64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.gasPrices) == 0 {
		return 0
	}
	var total float64
	for _, g := range m.gasPrices {
		total += g
	}
	return total / float64(len(m.gasPrices))
}

func (m *Metrics) SuccessRate() float64 {
	total := m.ordersTotal.Load()
	if total == 0 {
		return 0
	}
	return float64(m.ordersSuccess.Load()) / float64(total)
}

func (m *Metrics) Uptime() time.Duration {
	return time.Since(m.startTime)
}

func (m *Metrics) Summary() map[string]interface{} {
	return map[string]interface{}{
		"orders_total":     m.ordersTotal.Load(),
		"orders_success":   m.ordersSuccess.Load(),
		"orders_failed":    m.ordersFailed.Load(),
		"success_rate":     fmt.Sprintf("%.2f%%", m.SuccessRate()*100),
		"avg_latency_ms":   m.AvgLatency().Milliseconds(),
		"p99_latency_ms":   m.P99Latency().Milliseconds(),
		"avg_gas_gwei":     fmt.Sprintf("%.2f", m.AvgGasPrice()),
		"uptime":           m.Uptime().String(),
	}
}
