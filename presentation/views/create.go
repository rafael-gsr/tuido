// Package views contains the variations of views
package views

import (
	"errors"

	"todo/presentation/todo"

	tea "charm.land/bubbletea/v2"
)

type CreateHandler struct{}

func (CreateHandler) View(td todo.Todo) string {
	td.Input.Placeholder = "I need to..."
	return td.Input.View()
}

func (CreateHandler) Update(td todo.Todo, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		switch m.String() {
		case "esc":
			td = td.ChangeTab()
			return td, nil

		case "enter":
			if td.Input.Value() != "" {
				newItem := todo.ListItem{Label: td.Input.Value(), Selected: false}
				td.List = append(td.List, newItem)
				td.Input.Reset()
				td.Err = errors.New("")
				return td, nil
			}

			td.Err = errors.New("there is nothing to save")
			return td, nil

		}
	}

	var command tea.Cmd
	td.Input, command = td.Input.Update(msg)
	return td, command
}
