package styles

import "charm.land/lipgloss/v2"

var (
	FocusedListItemStyles   = lipgloss.NewStyle().Foreground(lipgloss.BrightBlue)
	UnfocusedListItemStyles = lipgloss.NewStyle().Foreground(lipgloss.Darken(lipgloss.White, 0.2))
	SelectedListItemStyles  = lipgloss.NewStyle().Foreground(lipgloss.Green)
	EmptyListStyles         = lipgloss.NewStyle().Foreground(lipgloss.Darken(lipgloss.White, 0.5))
)
