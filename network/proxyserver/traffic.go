package proxyserver

import "sync/atomic"

type TrafficMetricsModel struct {
	TotalRequests uint64
	SuccessCount  uint64
	ErrorCount    uint64
}

func NewTrafficMetrices() *TrafficMetricsModel {
	return &TrafficMetricsModel{}
}

func (m *TrafficMetricsModel) RecordRequest() {
	atomic.AddUint64(&m.TotalRequests, 1)
}

func (m *TrafficMetricsModel) RecordFailure() {
	atomic.AddUint64(&m.ErrorCount, 1)
}

func (m *TrafficMetricsModel) RecordSuccess() {
	atomic.AddUint64(&m.SuccessCount, 1) // Fixed: was ErrorCount
}

func (m *TrafficMetricsModel) GetStats() (uint64, uint64, uint64) {
	return atomic.LoadUint64(&m.TotalRequests),
		atomic.LoadUint64(&m.SuccessCount),
		atomic.LoadUint64(&m.ErrorCount)
}
