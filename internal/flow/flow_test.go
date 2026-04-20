package flow

import (
	"testing"
	"time"
)

func TestFlowMapUpdateAndSummary(t *testing.T) {
	fm := NewFlowMap()
	key := FlowKey{
		SrcIP:   [4]byte{1, 1, 1, 1},
		DstIP:   [4]byte{2, 2, 2, 2},
		SrcPort: 1234,
		DstPort: 80,
		Proto:   6,
	}
	first := time.Unix(100, 0)
	second := first.Add(2 * time.Second)

	fm.Update(key, first, 100, 60)
	fm.Update(key, second, 50, 30)

	stats := fm.GetFlow(key)
	if stats == nil {
		t.Fatal("expected flow stats")
	}
	if stats.PacketCount != 2 {
		t.Fatalf("expected 2 packets, got %d", stats.PacketCount)
	}
	if stats.ByteCount != 150 {
		t.Fatalf("expected 150 bytes, got %d", stats.ByteCount)
	}
	if !stats.FirstSeen.Equal(first) || !stats.LastSeen.Equal(second) {
		t.Fatalf("unexpected timestamps: first=%v last=%v", stats.FirstSeen, stats.LastSeen)
	}

	summary := fm.Summary()
	if summary.FlowCount != 1 || summary.TotalPackets != 2 || summary.TotalBytes != 150 {
		t.Fatalf("unexpected summary: %+v", summary)
	}
}
