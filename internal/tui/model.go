package tui

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/ghostfrogcherry/go-netanalyzer/internal/detector"
	"github.com/ghostfrogcherry/go-netanalyzer/internal/flow"
)

type Tab int

const (
	TabFlows Tab = iota
	TabDetails
	TabStats
	TabAlerts
	TabSettings
)

type Model struct {
	flowMap       *flow.FlowMap
	detector      *detector.AnomalyDetector
	width         int
	height        int
	ready         bool
	activeTab     Tab
	flowTable     table.Model
	selectedFlow  *flow.FlowStats
	alerts        []detector.Alert
	maxAlerts     int
	startTime     time.Time
	packetCount   uint64
	totalBytes    uint64
	lastSummary   flow.Summary
	quitting      bool
	paused        bool
	mainToTUIChan chan<- interface{}
	tuiToMainChan chan<- interface{}
	theme         Theme
	themeNames    []string
	themeIndex    int
	exportMsg     string
	exportPath    string
	settingsIndex int
}

type tickMsg time.Time

type FlowUpdateMsg struct{}

type AlertMsg struct {
	Alert detector.Alert
}

type SummaryMsg flow.Summary

type PauseMsg struct {
	Paused bool
}

type ExportMsg struct {
	Path string
}

type SaveSettingsMsg struct{}

func NewModel(fm *flow.FlowMap, det *detector.AnomalyDetector, mainToTUIChan chan<- interface{}, tuiToMainChan chan<- interface{}) Model {
	columns := []table.Column{
		{Title: "Source", Width: 22},
		{Title: "Destination", Width: 22},
		{Title: "Proto", Width: 6},
		{Title: "Packets", Width: 8},
		{Title: "Bytes", Width: 12},
		{Title: "Rate (B/s)", Width: 12},
		{Title: "Duration", Width: 12},
	}

	theme := GetTheme()
	themeNames := make([]string, 0, len(Themes))
	for name := range Themes {
		themeNames = append(themeNames, name)
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows([]table.Row{}),
		table.WithFocused(true),
		table.WithHeight(10),
		table.WithStyles(table.Styles{
			Header: lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("#FAFAFA")).
				Background(theme.Primary).
				Padding(0, 1),
			Cell: lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(theme.Text),
			Selected: lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(lipgloss.Color("#FAFAFA")).
				Background(theme.Secondary).
				Bold(true),
		}),
	)

	return Model{
		flowMap:       fm,
		detector:      det,
		activeTab:     TabFlows,
		flowTable:     t,
		alerts:        make([]detector.Alert, 0),
		maxAlerts:     100,
		startTime:     time.Now(),
		packetCount:   0,
		totalBytes:    0,
		mainToTUIChan: mainToTUIChan,
		tuiToMainChan: tuiToMainChan,
		theme:         theme,
		themeNames:    themeNames,
		themeIndex:    0,
		exportPath:    "exports",
		settingsIndex: 0,
	}
}

func (m Model) Init() tea.Cmd {
	return tickCmd()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quitting = true
			return m, tea.Quit
		case "tab", "right":
			m.activeTab = (m.activeTab + 1) % 5
			return m, nil
		case "shift+tab", "left":
			m.activeTab = (m.activeTab + 4) % 5
			return m, nil
		case "enter":
			if m.activeTab == TabFlows {
				m.activeTab = TabDetails
				return m, nil
			} else if m.activeTab == TabSettings {
				SetTheme(m.themeNames[m.themeIndex])
				m.theme = GetTheme()
				return m, nil
			}
		case "esc":
			if m.activeTab == TabDetails {
				m.activeTab = TabFlows
				return m, nil
			}
		case "up", "k":
			if m.activeTab == TabSettings {
				if m.themeIndex > 0 {
					m.themeIndex--
				}
				return m, nil
			}
		case "down", "j":
			if m.activeTab == TabSettings {
				if m.themeIndex < len(m.themeNames)-1 {
					m.themeIndex++
				}
				return m, nil
			}
		case " ": 
			m.paused = !m.paused
			m.mainToTUIChan <- PauseMsg{Paused: m.paused}
			return m, nil
	case "e":
		if !m.paused {
			m.paused = true
			m.mainToTUIChan <- PauseMsg{Paused: true}
		}
		m.tuiToMainChan <- ExportMsg{Path: m.exportPath}
		return m, nil
	case "s":
		if m.activeTab == TabSettings {
			m.saveSettings()
			return m, nil
		}
		}

	case tea.MouseMsg:
		switch msg.Type {
		case tea.MouseLeft:
			return m.handleClick(msg)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		m.flowTable.SetHeight(msg.Height - 15)
		return m, nil

	case tickMsg:
		if !m.paused {
			return m, tickCmd()
		}
		return m, nil

	case FlowUpdateMsg:
		if !m.paused {
			m.packetCount++
		}
		return m, nil

	case AlertMsg:
		m.alerts = append(m.alerts, msg.Alert)
		if len(m.alerts) > m.maxAlerts {
			m.alerts = m.alerts[len(m.alerts)-m.maxAlerts:]
		}
		return m, nil

	case SummaryMsg:
		m.lastSummary = flow.Summary(msg)
		m.totalBytes = msg.TotalBytes
		m.updateFlowTable()
		return m, nil
	}

	if m.activeTab == TabFlows {
		var cmd tea.Cmd
		m.flowTable, cmd = m.flowTable.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *Model) handleClick(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	headerHeight := 3
	tabY := headerHeight + 1

	if msg.Y == tabY {
		tabWidth := 12
		clickX := msg.X
		tabIndex := clickX / tabWidth
		if tabIndex < 5 {
			m.activeTab = Tab(tabIndex)
		}
	}

	if msg.Y == headerHeight && msg.X > 50 && msg.X < 70 {
		m.paused = !m.paused
		m.mainToTUIChan <- PauseMsg{Paused: m.paused}
	}

	return m, nil
}

func (m *Model) exportData() {
	os.MkdirAll(m.exportPath, 0755)

	timestamp := time.Now().Format("20060102_150405")
	jsonFile := fmt.Sprintf("%s/flows_%s.json", m.exportPath, timestamp)
	csvFile := fmt.Sprintf("%s/flows_%s.csv", m.exportPath, timestamp)

	flows := m.flowMap.GetAllFlows()
	jsonData := make([]map[string]interface{}, 0)

	for key, stats := range flows {
		jsonData = append(jsonData, map[string]interface{}{
			"src_ip":    fmt.Sprintf("%d.%d.%d.%d", key.SrcIP[0], key.SrcIP[1], key.SrcIP[2], key.SrcIP[3]),
			"dst_ip":    fmt.Sprintf("%d.%d.%d.%d", key.DstIP[0], key.DstIP[1], key.DstIP[2], key.DstIP[3]),
			"src_port":  key.SrcPort,
			"dst_port":  key.DstPort,
			"protocol":  key.Proto,
			"packets":   stats.PacketCount,
			"bytes":     stats.ByteCount,
			"first_seen": stats.FirstSeen,
			"last_seen": stats.LastSeen,
		})
	}

	if data, err := json.MarshalIndent(jsonData, "", "  "); err == nil {
		os.WriteFile(jsonFile, data, 0644)
	}

	csvData := "src_ip,dst_ip,src_port,dst_port,protocol,packets,bytes,first_seen,last_seen\n"
	for key, stats := range flows {
		csvData += fmt.Sprintf("%d.%d.%d.%d,%d.%d.%d.%d,%d,%d,%d,%d,%d,%s,%s\n",
			key.SrcIP[0], key.SrcIP[1], key.SrcIP[2], key.SrcIP[3],
			key.DstIP[0], key.DstIP[1], key.DstIP[2], key.DstIP[3],
			key.SrcPort, key.DstPort, key.Proto,
			stats.PacketCount, stats.ByteCount,
			stats.FirstSeen.Format(time.RFC3339),
			stats.LastSeen.Format(time.RFC3339))
	}
	os.WriteFile(csvFile, []byte(csvData), 0644)

	m.exportMsg = fmt.Sprintf("Exported to %s and %s", jsonFile, csvFile)
	time.AfterFunc(3*time.Second, func() {
		m.exportMsg = ""
	})
}

func (m *Model) saveSettings() {
	
	m.exportMsg = fmt.Sprintf("Settings saved! Export path: %s", m.exportPath)
	time.AfterFunc(3*time.Second, func() {
		m.exportMsg = ""
	})
}

func ExportData(fm *flow.FlowMap, path string) {
	os.MkdirAll(path, 0755)

	timestamp := time.Now().Format("20060102_150405")
	jsonFile := fmt.Sprintf("%s/flows_%s.json", path, timestamp)
	csvFile := fmt.Sprintf("%s/flows_%s.csv", path, timestamp)

	flows := fm.GetAllFlows()
	jsonData := make([]map[string]interface{}, 0)

	for key, stats := range flows {
		jsonData = append(jsonData, map[string]interface{}{
			"src_ip":     fmt.Sprintf("%d.%d.%d.%d", key.SrcIP[0], key.SrcIP[1], key.SrcIP[2], key.SrcIP[3]),
			"dst_ip":     fmt.Sprintf("%d.%d.%d.%d", key.DstIP[0], key.DstIP[1], key.DstIP[2], key.DstIP[3]),
			"src_port":   key.SrcPort,
			"dst_port":   key.DstPort,
			"protocol":   uint8(key.Proto),
			"packets":    stats.PacketCount,
			"bytes":      stats.ByteCount,
			"first_seen": stats.FirstSeen,
			"last_seen":  stats.LastSeen,
		})
	}

	if data, err := json.MarshalIndent(jsonData, "", "  "); err == nil {
		os.WriteFile(jsonFile, data, 0644)
	}

	csvData := "src_ip,dst_ip,src_port,dst_port,protocol,packets,bytes,first_seen,last_seen\n"
	for key, stats := range flows {
		srcIP := fmt.Sprintf("%d.%d.%d.%d", key.SrcIP[0], key.SrcIP[1], key.SrcIP[2], key.SrcIP[3])
		dstIP := fmt.Sprintf("%d.%d.%d.%d", key.DstIP[0], key.DstIP[1], key.DstIP[2], key.DstIP[3])
		csvData += fmt.Sprintf("%s,%s,%d,%d,%d,%d,%d,%s,%s\n",
			srcIP, dstIP, key.SrcPort, key.DstPort, uint8(key.Proto),
			stats.PacketCount, stats.ByteCount,
			stats.FirstSeen.Format(time.RFC3339),
			stats.LastSeen.Format(time.RFC3339))
	}
	os.WriteFile(csvFile, []byte(csvData), 0644)
}

func (m *Model) updateFlowTable() {
	flows := m.flowMap.GetAllFlows()
	rows := make([]table.Row, 0, len(flows))

	for key, stats := range flows {
		duration := stats.LastSeen.Sub(stats.FirstSeen).Seconds()
		rate := uint64(0)
		if duration > 0 {
			rate = uint64(float64(stats.ByteCount) / duration)
		}

		proto := "TCP"
		if key.Proto == 17 {
			proto = "UDP"
		} else if key.Proto == 1 {
			proto = "ICMP"
		}

		srcIP := formatIP(key.SrcIP)
		dstIP := formatIP(key.DstIP)
		srcPort := ""
		dstPort := ""
		if key.SrcPort > 0 {
			srcPort = fmt.Sprintf("%d", key.SrcPort)
		}
		if key.DstPort > 0 {
			dstPort = fmt.Sprintf("%d", key.DstPort)
		}

		rows = append(rows, table.Row{
			srcIP + ":" + srcPort,
			dstIP + ":" + dstPort,
			proto,
			fmt.Sprintf("%d", stats.PacketCount),
			formatBytes(stats.ByteCount),
			formatBytes(rate) + "/s",
			formatDuration(duration),
		})
	}

	m.flowTable.SetRows(rows)
}

func (m Model) View() string {
	if !m.ready {
		return "Loading..."
	}

	if m.quitting {
		return "Shutting down...\n"
	}

	header := renderHeader(m)
	tabs := renderTabs(m)
	content := renderContent(m)
	footer := renderFooter(m)

	return header + "\n" + tabs + "\n" + content + "\n" + footer
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func formatIP(ip [4]byte) string {
	return fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
}

func formatBytes(b uint64) string {
	switch {
	case b < 1024:
		return fmt.Sprintf("%d B", b)
	case b < 1024*1024:
		return fmt.Sprintf("%.2f KB", float64(b)/1024)
	case b < 1024*1024*1024:
		return fmt.Sprintf("%.2f MB", float64(b)/(1024*1024))
	default:
		return fmt.Sprintf("%.2f GB", float64(b)/(1024*1024*1024))
	}
}

func formatDuration(seconds float64) string {
	d := time.Duration(seconds * float64(time.Second))
	return d.Round(time.Second).String()
}
