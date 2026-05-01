package theme

import "charm.land/lipgloss/v2"

var (
	ColorBgDark    = lipgloss.Color("#1a1a2e")
	ColorBgLight   = lipgloss.Color("#16213e")
	ColorPrimary   = lipgloss.Color("#e94560")
	ColorSecondary = lipgloss.Color("#0f3460")
	ColorGold      = lipgloss.Color("#ffd700")
	ColorText      = lipgloss.Color("#e0e0e0")
	ColorTextDim   = lipgloss.Color("#808080")
	ColorSuccess   = lipgloss.Color("#00ff00")
	ColorDanger    = lipgloss.Color("#ff4444")
	ColorWarning   = lipgloss.Color("#ffaa00")
	ColorHP        = lipgloss.Color("#ff6b6b")
	ColorMP        = lipgloss.Color("#4dabf7")
	ColorXP        = lipgloss.Color("#51cf66")
)

type Styles struct {
	Title          lipgloss.Style
	Subtitle       lipgloss.Style
	Body           lipgloss.Style
	Highlight      lipgloss.Style
	Dim            lipgloss.Style
	Success        lipgloss.Style
	Danger         lipgloss.Style
	Warning        lipgloss.Style
	MenuItem       lipgloss.Style
	MenuItemSelected lipgloss.Style
	StatusBar      lipgloss.Style
	Sidebar        lipgloss.Style
	Panel          lipgloss.Style
	PanelTitle     lipgloss.Style
}

func NewStyles() Styles {
	return Styles{
		Title: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGold).
			Background(ColorBgDark).
			Align(lipgloss.Center).
			Padding(0, 2),
		Subtitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorSecondary).
			Align(lipgloss.Center),
		Body: lipgloss.NewStyle().
			Foreground(ColorText),
		Highlight: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorPrimary),
		Dim: lipgloss.NewStyle().
			Foreground(ColorTextDim),
		Success: lipgloss.NewStyle().
			Foreground(ColorSuccess),
		Danger: lipgloss.NewStyle().
			Foreground(ColorDanger),
		Warning: lipgloss.NewStyle().
			Foreground(ColorWarning),
		MenuItem: lipgloss.NewStyle().
			Foreground(ColorText).
			PaddingLeft(2),
		MenuItemSelected: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGold).
			Background(ColorSecondary).
			PaddingLeft(2),
		StatusBar: lipgloss.NewStyle().
			Foreground(ColorText).
			Background(ColorSecondary).
			Padding(0, 1),
		Sidebar: lipgloss.NewStyle().
			Foreground(ColorText).
			Background(ColorBgLight).
			Padding(1, 2),
		Panel: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorSecondary).
			Padding(1, 2),
		PanelTitle: lipgloss.NewStyle().
			Bold(true).
			Foreground(ColorGold).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(ColorSecondary),
	}
}

func DefaultStyles() Styles {
	return NewStyles()
}
