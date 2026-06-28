package main

import (
	"fmt"
	"os"

	"todo/presentation/todo"
	"todo/presentation/views"

	tea "charm.land/bubbletea/v2"
)

func main() {
	model := todo.InitialState(views.CreateHandler{}, views.ListHandler{})
	program := tea.NewProgram(model)
	if _, err := program.Run(); err != nil {
		fmt.Printf("error: %s", err)
		os.Exit(1)
	}
}
