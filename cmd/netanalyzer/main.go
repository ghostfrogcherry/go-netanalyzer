package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/ghostfrogcherry/go-netanalyzer/internal/detector"
	"github.com/ghostfrogcherry/go-netanalyzer/internal/flow"
)

var (
	iface          = flag.String("i", "", "interface to capture from (empty to read from file)")
	file           = flag.String("r", "", "PCAP file to read from")
	bpf            = flag.String("bpf", "", "BPF filter expression (e.g., 'tcp port 80')")
	interval       = flag.Duration("interval", 5*time.Second, "reporting interval")
	output         = flag.String("o", "", "output JSON alerts file (optional)")
	thresh         = flag.Float64("thresh", 3.0, "z-score threshold for anomaly detection")
	byteRateThresh = flag.Float64("byteratethresh", 1000.0, "byte rate spike threshold (bytes/sec)")
)

func main() {
	flag.Parse()

	var handle *pcap.Handle
	var err error
	if *iface != "" {
		handle, err = pcap.OpenLive(*iface, 1600, true, pcap.BlockForever)
		if err != nil {
			log.Fatalf("Error opening device %s: %v", *iface, err)
		}
		defer handle.Close()
		if *bpf != "" {
			if err = handle.SetBPFFilter(*bpf); err != nil {
				log.Fatalf("Error setting BPF filter: %v", err)
			}
		}
		log.Printf("Listening on %s", *iface)
	} else if *file != "" {
		handle, err = pcap.OpenOffline(*file)
		if err != nil {
			log.Fatalf("Error opening pcap file %s: %v", *file, err)
		}
		defer handle.Close()
		if *bpf != "" {
			if err = handle.SetBPFFilter(*bpf); err != nil {
				log.Fatalf("Error setting BPF filter: %v", err)
			}
		}
		log.Printf("Reading from %s", *file)
	} else {
		log.Fatalf("Must specify either -i or -r")
	}

	packetSource := gopacket.NewPacketSource(handle, handle.LinkType())
	packets := packetSource.Packets()

	// Flow map and detector
	fm := flow.NewFlowMap()
	anomDetector := detector.NewAnomalyDetector(*thresh, *byteRateThresh)
	alertCh := make(chan detector.Alert)
	done := make(chan struct{})

	go func() {
		for alert := range alertCh {
			if *output != "" {
				// For simplicity, we just append to file; in prod use proper logging.
				f, err := os.OpenFile(*output, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
				if err == nil {
					f.WriteString(alert.JSON() + "\n")
					f.Close()
				}
			}
			log.Printf("ALERT: %s", alert.Message)
		}
	}()

	// Ticker for periodic reporting
	ticker := time.NewTicker(*interval)
	defer ticker.Stop()

	// Handle Ctrl+C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt)

	// Processing loop
	for {
		select {
		case packet, ok := <-packets:
			if !ok {
				// No more packets
				close(done)
				return
			}
			// Process packet
			processPacket(packet, fm, anomDetector, alertCh)
		case <-ticker.C:
			// Report summary
			report := fm.Summary()
			log.Printf("Summary: %d flows, %d total packets, %d total bytes",
				report.FlowCount, report.TotalPackets, report.TotalBytes)
		case <-sigChan:
			log.Println("Received interrupt, shutting down...")
			close(done)
			return
		}
	}
}

func processPacket(packet gopacket.Packet, fm *flow.FlowMap, det *detector.AnomalyDetector, alertCh chan<- detector.Alert) {
	// Extract IPv4 and TCP/UDP layers
	ipLayer := packet.Layer(layers.LayerTypeIPv4)
	tcpLayer := packet.Layer(layers.LayerTypeTCP)
	udpLayer := packet.Layer(layers.LayerTypeUDP)

	if ipLayer == nil {
		// Not IPv4, ignore for simplicity
		return
	}
	ip := ipLayer.(*layers.IPv4)
	var proto flow.IPProtocol
	var srcPort, dstPort uint16
	var l4Payload []byte
	var l4Len int
	if tcpLayer != nil {
		tcp := tcpLayer.(*layers.TCP)
		proto = flow.IPProtocol(layers.IPProtocolTCP)
		srcPort = uint16(tcp.SrcPort)
		dstPort = uint16(tcp.DstPort)
		l4Payload = tcp.Payload
		l4Len = len(tcp.Payload)
	} else if udpLayer != nil {
		udp := udpLayer.(*layers.UDP)
		proto = flow.IPProtocol(layers.IPProtocolUDP)
		srcPort = uint16(udp.SrcPort)
		dstPort = uint16(udp.DstPort)
		l4Payload = udp.Payload
		l4Len = len(udp.Payload)
	} else {
		// Other protocols (ICMP, etc.) - we still count as flow but no ports
		proto = flow.IPProtocol(ipLayer.(*layers.IPv4).Protocol)
		// Use zero ports
		srcPort = 0
		dstPort = 0
		l4Payload = ipLayer.LayerPayload()
		l4Len = len(l4Payload)
	}

	// Build flow key (canonical ordering to treat bidirectional as same flow? We'll keep unidirectional for simplicity)
	key := flow.FlowKey{
		SrcIP:   [4]byte{ip.SrcIP[0], ip.SrcIP[1], ip.SrcIP[2], ip.SrcIP[3]},
		DstIP:   [4]byte{ip.DstIP[0], ip.DstIP[1], ip.DstIP[2], ip.DstIP[3]},
		SrcPort: srcPort,
		DstPort: dstPort,
		Proto:   proto,
	}

	// Update flow metrics
	fm.Update(key, packet.Metadata().Timestamp, uint64(len(packet.Data())), uint64(l4Len))

	// Detect anomalies
	alerts := det.Detect(key, fm.GetFlow(key), packet.Metadata().Timestamp)
	for _, a := range alerts {
		alertCh <- a
	}
}
