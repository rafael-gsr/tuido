// Package template contains the common templates of the app
package template

import (
	"fmt"

	"todo/application/constants"
	"todo/ui/styles"
)

func processCommands(commands [][2]string) string {
	separator := "·"
	processed := ""

	for _, value := range commands {
		processed = fmt.Sprintf("%s \n%s %s %s", processed, value[0], separator, value[1])
	}

	return processed
}

func FooterView(tab constants.Tab) string {
	commands := ""

	createCommands := [][2]string{
		{"enter", "save"},
		{"esc", "cancel"},
	}

	listCommands := [][2]string{
		{"q", "quit"},
		{"tab", "change tab"},
		{"enter/space", "mark as done"},
		{"d", "delete"},
	}

	switch tab {
	case constants.CreateTab:
		commands = processCommands(createCommands)

	case constants.ListTab:
		commands = processCommands(listCommands)
	}

	commands = styles.CommandsStyles.Render(commands)

	return commands
}
