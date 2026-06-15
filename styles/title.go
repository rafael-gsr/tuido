package styles

import (
	"charm.land/lipgloss/v2"
)

var (
	TitleStyles    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.BrightWhite).Underline(true).Blink(true)
	SubtitleStyles = lipgloss.NewStyle().Foreground(lipgloss.Darken(lipgloss.BrightWhite, 0.5)).Italic(true)
)
