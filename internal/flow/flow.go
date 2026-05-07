package flow

import (
	"sync"
	"time"
)

// IPProtocol is the IP protocol number (uint8).
type IPProtocol uint8

// FlowKey identifies a network flow (unidirectional for simplicity).
type FlowKey struct {
	SrcIP, DstIP     [4]byte // IPv4 address
	SrcPort, DstPort uint16
	Proto            IPProtocol
}

// FlowStats holds metrics for a flow.
type FlowStats struct {
	Key         FlowKey
	FirstSeen   time.Time
	LastSeen    time.Time
	PacketCount uint64
	ByteCount   uint64
	L4ByteCount uint64 // payload bytes of L4 (TCP/UDP)
}

// FlowMap is a thread-safe map of flows.
type FlowMap struct {
	mu    sync.RWMutex
	flows map[FlowKey]*FlowStats
}

// NewFlowMap creates a new FlowMap.
func NewFlowMap() *FlowMap {
	return &FlowMap{
		flows: make(map[FlowKey]*FlowStats),
	}
}

// Update updates flow stats with a packet.
func (fm *FlowMap) Update(key FlowKey, t time.Time, packetBytes, l4Bytes uint64) {
	fm.mu.Lock()
	defer fm.mu.Unlock()
	if flow, exists := fm.flows[key]; exists {
		flow.PacketCount++
		flow.ByteCount += packetBytes
		flow.L4ByteCount += l4Bytes
		flow.LastSeen = t
	} else {
		fm.flows[key] = &FlowStats{
			Key:         key,
			FirstSeen:   t,
			LastSeen:    t,
			PacketCount: 1,
			ByteCount:   packetBytes,
			L4ByteCount: l4Bytes,
		}
	}
}

// GetFlow returns a copy of the FlowStats for the given key.
func (fm *FlowMap) GetFlow(key FlowKey) *FlowStats {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	if f, exists := fm.flows[key]; exists {
		// Return a copy to avoid race conditions
		copy := *f
		return &copy
	}
	return nil
}

// Summary returns aggregate stats.
func (fm *FlowMap) Summary() Summary {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	var totalPackets, totalBytes uint64
	for _, f := range fm.flows {
		totalPackets += f.PacketCount
		totalBytes += f.ByteCount
	}
	return Summary{
		FlowCount:    uint64(len(fm.flows)),
		TotalPackets: totalPackets,
		TotalBytes:   totalBytes,
	}
}

// Summary holds aggregate statistics.
type Summary struct {
	FlowCount    uint64
	TotalPackets uint64
	TotalBytes   uint64
}

// GetAllFlows returns a copy of all flows in the map.
func (fm *FlowMap) GetAllFlows() map[FlowKey]FlowStats {
	fm.mu.RLock()
	defer fm.mu.RUnlock()
	flows := make(map[FlowKey]FlowStats, len(fm.flows))
	for k, v := range fm.flows {
		flows[k] = *v
	}
	return flows
}
