package detector

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/ghostfrogcherry/go-netanalyzer/internal/flow"
)

// Alert represents a detected anomaly.
type Alert struct {
	Timestamp time.Time    `json:"timestamp"`
	FlowKey   flow.FlowKey `json:"flow_key"`
	Type      string       `json:"type"` // e.g., "byte_rate_spike", "zscore_outlier"
	Message   string       `json:"message"`
	Value     float64      `json:"value"`     // the measured value that triggered the alert
	Threshold float64      `json:"threshold"` // threshold used
}

// JSON returns the alert as a JSON string.
func (a Alert) JSON() string {
	b, _ := json.Marshal(a)
	return string(b)
}

// AnomalyDetector holds detection logic and state.
type AnomalyDetector struct {
	zscoreThresh   float64
	byteRateThresh float64
	maxSamples     int
	flowStats      map[flow.FlowKey]*flowStats
}

// ZScoreThresh returns the z-score threshold.
func (ad *AnomalyDetector) ZScoreThresh() float64 {
	return ad.zscoreThresh
}

// ByteRateThresh returns the byte rate threshold.
func (ad *AnomalyDetector) ByteRateThresh() float64 {
	return ad.byteRateThresh
}

type flowStats struct {
	// For byte rate we need recent samples: we keep last N byte counts and timestamps.
	packetTimes []time.Time
	packetBytes []uint64
	maxSamples  int
}

// NewAnomalyDetector returns a detector with given thresholds.
func NewAnomalyDetector(zscoreThresh, byteRateThresh float64) *AnomalyDetector {
	return &AnomalyDetector{
		zscoreThresh:   zscoreThresh,
		byteRateThresh: byteRateThresh,
		maxSamples:     10,
		flowStats:      make(map[flow.FlowKey]*flowStats),
	}
}

// Detect analyzes a flow update and returns any alerts.
// It is called per packet with the current flow stats.
func (ad *AnomalyDetector) Detect(key flow.FlowKey, f *flow.FlowStats, t time.Time) []Alert {
	var alerts []Alert
	fs := ad.getOrCreateFlowStats(key)

	// Update sample windows
	fs.packetTimes = append(fs.packetTimes, t)
	fs.packetBytes = append(fs.packetBytes, f.ByteCount) // cumulative bytes up to this packet
	if len(fs.packetTimes) > fs.maxSamples {
		fs.packetTimes = fs.packetTimes[1:]
		fs.packetBytes = fs.packetBytes[1:]
	}

	// Need at least 2 samples to compute a rate
	if len(fs.packetTimes) >= 2 {
		// Compute byte rate over the window: (lastBytes - firstBytes) / (lastTime - firstTime)
		firstBytes := fs.packetBytes[0]
		lastBytes := fs.packetBytes[len(fs.packetBytes)-1]
		firstTime := fs.packetTimes[0]
		lastTime := fs.packetTimes[len(fs.packetTimes)-1]
		if !lastTime.Equal(firstTime) {
			byteRate := float64(lastBytes-firstBytes) / lastTime.Sub(firstTime).Seconds()
			// Simple threshold alert
			if byteRate > ad.byteRateThresh {
				alerts = append(alerts, Alert{
					Timestamp: t,
					FlowKey:   key,
					Type:      "byte_rate_spike",
					Message:   fmt.Sprintf("High byte rate: %.2f bytes/sec", byteRate),
					Value:     byteRate,
					Threshold: ad.byteRateThresh,
				})
			}
			// For z-score we need a series of rates; we'll compute rate per packet pair? Simpler: compute rate per sample interval and store.
			// We'll implement a simple z-score over the window of rates.
			// Compute rate between consecutive samples.
			if len(fs.packetTimes) >= 3 {
				var rates []float64
				for i := 1; i < len(fs.packetTimes); i++ {
					deltaBytes := float64(fs.packetBytes[i] - fs.packetBytes[i-1])
					deltaSec := fs.packetTimes[i].Sub(fs.packetTimes[i-1]).Seconds()
					if deltaSec > 0 {
						rates = append(rates, deltaBytes/deltaSec)
					}
				}
				if len(rates) >= 2 {
					avg, stddev := computeMeanStdDev(rates)
					if stddev > 0 {
						zscore := (rates[len(rates)-1] - avg) / stddev
						if zscore > ad.zscoreThresh {
							alerts = append(alerts, Alert{
								Timestamp: t,
								FlowKey:   key,
								Type:      "zscore_outlier",
								Message:   fmt.Sprintf("Z-score outlier: %.2f", zscore),
								Value:     zscore,
								Threshold: ad.zscoreThresh,
							})
						}
					}
				}
			}
		}
	}
	return alerts
}

// getOrCreateFlowStats returns the flowStats for key, creating if needed.
func (ad *AnomalyDetector) getOrCreateFlowStats(key flow.FlowKey) *flowStats {
	if fs, ok := ad.flowStats[key]; ok {
		return fs
	}
	fs := &flowStats{
		packetTimes: make([]time.Time, 0, ad.maxSamples),
		packetBytes: make([]uint64, 0, ad.maxSamples),
		maxSamples:  ad.maxSamples,
	}
	ad.flowStats[key] = fs
	return fs
}

// computeMeanStdDev returns mean and sample standard deviation.
func computeMeanStdDev(vals []float64) (float64, float64) {
	if len(vals) == 0 {
		return 0, 0
	}
	var sum float64
	for _, v := range vals {
		sum += v
	}
	mean := sum / float64(len(vals))
	var sqSum float64
	for _, v := range vals {
		diff := v - mean
		sqSum += diff * diff
	}
	stddev := 0.0
	if len(vals) > 1 {
		stddev = sqrt(sqSum / float64(len(vals)-1))
	}
	return mean, stddev
}

func sqrt(x float64) float64 {
	// Simple implementation using Babylonian method
	if x == 0 {
		return 0
	}
	guess := x / 2
	for i := 0; i < 10; i++ {
		guess = (guess + x/guess) / 2
	}
	return guess
}
