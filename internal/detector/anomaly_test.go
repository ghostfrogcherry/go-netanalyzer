package detector

import (
	"testing"
	"time"

	"github.com/ghostfrogcherry/go-netanalyzer/internal/flow"
)

func TestDetectorTriggersByteRateAlert(t *testing.T) {
	key := flow.FlowKey{
		SrcIP:   [4]byte{10, 0, 0, 1},
		DstIP:   [4]byte{10, 0, 0, 2},
		SrcPort: 5000,
		DstPort: 443,
		Proto:   6,
	}
	det := NewAnomalyDetector(10.0, 100.0)

	first := &flow.FlowStats{Key: key, ByteCount: 100}
	if alerts := det.Detect(key, first, time.Unix(100, 0)); len(alerts) != 0 {
		t.Fatalf("expected no alert on first sample, got %d", len(alerts))
	}

	second := &flow.FlowStats{Key: key, ByteCount: 400}
	alerts := det.Detect(key, second, time.Unix(101, 0))
	if len(alerts) == 0 {
		t.Fatal("expected byte rate alert")
	}
	if alerts[0].Type != "byte_rate_spike" {
		t.Fatalf("expected byte_rate_spike, got %s", alerts[0].Type)
	}
}
