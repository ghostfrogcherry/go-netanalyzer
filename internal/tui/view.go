package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
)

var subtitleStyle = lipgloss.NewStyle().
	Foreground(lipgloss.Color("#626262"))

func renderHeader(m Model) string {
	theme := m.theme

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(theme.Primary).
		Padding(0, 1).
		Render("⚡ GO-NETANALYZER")

	uptime := time.Since(m.startTime).Round(time.Second)
	liveIndicator := lipgloss.NewStyle().
		Foreground(theme.LiveIndicator).
		Bold(true).
		Render("● LIVE")

	pauseBtn := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(theme.Warning).
		Padding(0, 1).
		Render(func() string {
			if m.paused {
				return "▶ RESUME"
			}
			return "⏸ PAUSE"
		}())

	subtitle := lipgloss.NewStyle().
		Foreground(theme.Text).
		Render(fmt.Sprintf("Uptime: %s | Packets: %d | Bytes: %s",
			uptime, m.packetCount, formatBytes(m.totalBytes)))

	header := lipgloss.JoinHorizontal(lipgloss.Top, title, "  ", liveIndicator, "  ", pauseBtn)
	return lipgloss.JoinVertical(lipgloss.Left, header, subtitle)
}

func renderFooter(m Model) string {
	theme := m.theme
	subtitle := lipgloss.NewStyle().Foreground(theme.Text)

	footerItems := []string{
		subtitle.Render("TAB: tabs"),
		subtitle.Render("↑↓: nav"),
		subtitle.Render("Space: pause"),
		subtitle.Render("E: export"),
		subtitle.Render("Q: quit"),
	}

	if m.exportMsg != "" {
		exportStyle := lipgloss.NewStyle().
			Foreground(theme.Success).
			Bold(true)
		footerItems = append(footerItems, exportStyle.Render(m.exportMsg))
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, footerItems...)
}

func renderTabs(m Model) string {
	theme := m.theme

	tabStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(lipgloss.Color("#3C3C3C")).
		Padding(0, 3).
		MarginRight(1)

	activeTabStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#FAFAFA")).
		Background(theme.Primary).
		Bold(true).
		Padding(0, 3).
		MarginRight(1)

	tabs := []string{
		renderTab("Flows", m.activeTab == TabFlows, tabStyle, activeTabStyle),
		renderTab("Details", m.activeTab == TabDetails, tabStyle, activeTabStyle),
		renderTab("Statistics", m.activeTab == TabStats, tabStyle, activeTabStyle),
		renderTab("Alerts", m.activeTab == TabAlerts, tabStyle, activeTabStyle),
		renderTab("Settings", m.activeTab == TabSettings, tabStyle, activeTabStyle),
	}

	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func renderTab(label string, active bool, tabStyle, activeTabStyle lipgloss.Style) string {
	if active {
		return activeTabStyle.Render(label)
	}
	return tabStyle.Render(label)
}

func renderContent(m Model) string {
	switch m.activeTab {
	case TabFlows:
		return renderFlowsTab(m)
	case TabDetails:
		return renderDetailsTab(m)
	case TabStats:
		return renderStatsTab(m)
	case TabAlerts:
		return renderAlertsTab(m)
	case TabSettings:
		return renderSettingsTab(m)
	}
	return ""
}

func renderFlowsTab(m Model) string {
	return m.flowTable.View()
}

func renderDetailsTab(m Model) string {
	theme := m.theme

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		Width(80)

	infoStyle := lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true)

	if m.flowTable.SelectedRow() == nil {
		return boxStyle.Render("No flow selected. Go to Flows tab and select a flow with Enter.")
	}

	row := m.flowTable.SelectedRow()
	return boxStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			infoStyle.Render("⚡ FLOW DETAILS"),
			"",
			fmt.Sprintf("Source: %s", row[0]),
			fmt.Sprintf("Destination: %s", row[1]),
			fmt.Sprintf("Protocol: %s", row[2]),
			fmt.Sprintf("Packets: %s", row[3]),
			fmt.Sprintf("Bytes: %s", row[4]),
			fmt.Sprintf("Rate: %s", row[5]),
			fmt.Sprintf("Duration: %s", row[6]),
		),
	)
}

func renderStatsTab(m Model) string {
	theme := m.theme

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		MarginRight(2)

	infoStyle := lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true)

	warningStyle := lipgloss.NewStyle().
		Foreground(theme.Warning).
		Bold(true)

	summary := m.lastSummary

	leftBox := boxStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			infoStyle.Render("📊 FLOW STATISTICS"),
			"",
			fmt.Sprintf("Active Flows: %d", summary.FlowCount),
			fmt.Sprintf("Total Packets: %d", summary.TotalPackets),
			fmt.Sprintf("Total Bytes: %s", formatBytes(summary.TotalBytes)),
		),
	)

	midBox := boxStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			warningStyle.Render("⚠️  ANOMALIES"),
			"",
			fmt.Sprintf("Alerts Raised: %d", len(m.alerts)),
			fmt.Sprintf("Z-Score Thresh: %.1f", m.detector.ZScoreThresh()),
			fmt.Sprintf("Byte Rate Thresh: %.0f", m.detector.ByteRateThresh()),
		),
	)

	avgRate := uint64(0)
	elapsed := time.Since(m.startTime).Seconds()
	if elapsed > 0 {
		avgRate = uint64(float64(summary.TotalBytes) / elapsed)
	}

	rightBox := boxStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			infoStyle.Render("⏱️  TIMING"),
			"",
			fmt.Sprintf("Uptime: %s", time.Since(m.startTime).Round(time.Second)),
			fmt.Sprintf("Avg Rate: %s/s", formatBytes(avgRate)),
		),
	)

	return lipgloss.JoinHorizontal(lipgloss.Top, leftBox, midBox, rightBox)
}

func renderAlertsTab(m Model) string {
	theme := m.theme

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Alert).
		Padding(1, 2).
		Height(12).
		Width(80)

	alertStyle := lipgloss.NewStyle().
		Foreground(theme.Alert).
		Bold(true)

	if len(m.alerts) == 0 {
		return boxStyle.Render("No alerts yet...")
	}

	var alertLines []string
	start := len(m.alerts) - 10
	if start < 0 {
		start = 0
	}

	for i := start; i < len(m.alerts); i++ {
		alert := m.alerts[i]
		line := alertStyle.Render(fmt.Sprintf("[%s] %s",
			alert.Timestamp.Format("15:04:05"),
			alert.Message,
		))
		alertLines = append(alertLines, line)
	}

	return boxStyle.Render(lipgloss.JoinVertical(lipgloss.Left, alertLines...))
}

func renderSettingsTab(m Model) string {
	theme := m.theme

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		Width(80)

	infoStyle := lipgloss.NewStyle().
		Foreground(theme.Success).
		Bold(true)

	content := lipgloss.JoinVertical(lipgloss.Left,
		infoStyle.Render("⚙️  SETTINGS"),
		"",
		fmt.Sprintf("Current Theme: %s", theme.Name),
		"",
		infoStyle.Render("Available Themes:"),
	)

	var themeList []string
	for i, name := range m.themeNames {
		if i == m.themeIndex {
			themeList = append(themeList, fmt.Sprintf("> %s", Themes[name].Name))
		} else {
			themeList = append(themeList, fmt.Sprintf("  %s", Themes[name].Name))
		}
	}

	content = lipgloss.JoinVertical(lipgloss.Left,
		content,
		lipgloss.JoinVertical(lipgloss.Left, themeList...),
		"",
		infoStyle.Render("Export Settings:"),
		fmt.Sprintf("  Export Path: %s", m.exportPath),
		"",
		subtitleStyle.Render("Use ↑↓ to navigate, Enter to select/save, E to export now"),
	)

	return boxStyle.Render(content)
}
