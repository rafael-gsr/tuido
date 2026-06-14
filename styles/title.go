package styles

import (
	"charm.land/lipgloss/v2"
)

var (
	TitleStyles    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightWhite).Background(lipgloss.Darken(lipgloss.White, 0.8))
	SubtitleStyles = lipgloss.NewStyle().Foreground(lipgloss.Darken(lipgloss.BrightWhite, 0.5)).Italic(true)
)
