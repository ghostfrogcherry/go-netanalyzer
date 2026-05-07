package tui

import "github.com/charmbracelet/lipgloss"

type Theme struct {
	Name           string
	Primary        lipgloss.Color
	Secondary      lipgloss.Color
	Background     lipgloss.Color
	Text           lipgloss.Color
	Alert          lipgloss.Color
	Success        lipgloss.Color
	Warning        lipgloss.Color
	Border         lipgloss.Color
	LiveIndicator  lipgloss.Color
}

var Themes = map[string]Theme{
	"purple": {
		Name:          "Purple Haze",
		Primary:       lipgloss.Color("#7D56F4"),
		Secondary:     lipgloss.Color("#5A3EA1"),
		Background:    lipgloss.Color("#1A1A2E"),
		Text:          lipgloss.Color("#D4D4D4"),
		Alert:         lipgloss.Color("#FF5F87"),
		Success:       lipgloss.Color("#50FA7B"),
		Warning:       lipgloss.Color("#FFB86C"),
		Border:        lipgloss.Color("#7D56F4"),
		LiveIndicator: lipgloss.Color("#FF0000"),
	},
	"ocean": {
		Name:          "Ocean Blue",
		Primary:       lipgloss.Color("#0987A0"),
		Secondary:     lipgloss.Color("#065F73"),
		Background:    lipgloss.Color("#0F1419"),
		Text:          lipgloss.Color("#C9D1D9"),
		Alert:         lipgloss.Color("#F85149"),
		Success:       lipgloss.Color("#3FB950"),
		Warning:       lipgloss.Color("#D29922"),
		Border:        lipgloss.Color("#0987A0"),
		LiveIndicator: lipgloss.Color("#FF0000"),
	},
	"forest": {
		Name:          "Forest Green",
		Primary:       lipgloss.Color("#50C878"),
		Secondary:     lipgloss.Color("#2E8B57"),
		Background:    lipgloss.Color("#1A1A1A"),
		Text:          lipgloss.Color("#E0E0E0"),
		Alert:         lipgloss.Color("#FF6B6B"),
		Success:       lipgloss.Color("#98FB98"),
		Warning:       lipgloss.Color("#FFD700"),
		Border:        lipgloss.Color("#50C878"),
		LiveIndicator: lipgloss.Color("#FF0000"),
	},
	"sunset": {
		Name:          "Sunset Orange",
		Primary:       lipgloss.Color("#FF8C42"),
		Secondary:     lipgloss.Color("#E8652A"),
		Background:    lipgloss.Color("#1A1A1A"),
		Text:          lipgloss.Color("#FFE4C4"),
		Alert:         lipgloss.Color("#FF6B6B"),
		Success:       lipgloss.Color("#90EE90"),
		Warning:       lipgloss.Color("#FFD700"),
		Border:        lipgloss.Color("#FF8C42"),
		LiveIndicator: lipgloss.Color("#FF0000"),
	},
	"mono": {
		Name:          "Monochrome",
		Primary:       lipgloss.Color("#FFFFFF"),
		Secondary:     lipgloss.Color("#AAAAAA"),
		Background:    lipgloss.Color("#000000"),
		Text:          lipgloss.Color("#FFFFFF"),
		Alert:         lipgloss.Color("#FF0000"),
		Success:       lipgloss.Color("#00FF00"),
		Warning:       lipgloss.Color("#FFFF00"),
		Border:        lipgloss.Color("#FFFFFF"),
		LiveIndicator: lipgloss.Color("#FF0000"),
	},
}

var currentTheme = Themes["purple"]

func SetTheme(name string) {
	if theme, ok := Themes[name]; ok {
		currentTheme = theme
	}
}

func GetTheme() Theme {
	return currentTheme
}
