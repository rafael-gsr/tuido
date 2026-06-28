// Package todo contains the base implementation of the model and controllers
package todo

import (
	"errors"
	"fmt"

	"todo/application/constants"
	"todo/ui/template"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

type ListItem struct {
	Label    string
	Selected bool
}

type Handlers interface {
	Update(td Todo, message tea.Msg) (tea.Model, tea.Cmd)
	View(td Todo) string
}

type Todo struct {
	Cursor        int
	List          []ListItem
	Input         textinput.Model
	Tab           constants.Tab
	CreateHandler Handlers
	ListHandler   Handlers
	Err           error
}

func InitialState(CreateHandler Handlers, ListHandler Handlers) Todo {
	input := textinput.New()
	input.SetWidth(60)
	input.Focus()

	defaultTab := constants.CreateTab
	return Todo{Tab: defaultTab, Input: input, CreateHandler: CreateHandler, ListHandler: ListHandler, Err: errors.New("")}
}

func (td Todo) Init() tea.Cmd {
	return nil
}

func (td Todo) ChangeTab() Todo {
	if td.Tab == constants.CreateTab {
		td.Tab = constants.ListTab
		td.Input.Blur()
	} else {
		td.Tab = constants.CreateTab
		td.Input.Focus()
	}

	return td
}

func (td Todo) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:

		key := m.String()
		switch key {
		case "ctrl+c":
			return td, tea.Quit

		case "tab":
			td = td.ChangeTab()
			td.Err = errors.New("")
			return td, nil
		}

		switch td.Tab {
		case constants.CreateTab:
			return td.CreateHandler.Update(td, msg)

		case constants.ListTab:
			return td.ListHandler.Update(td, msg)

		}
	}

	return td, nil
}

func (td Todo) View() tea.View {
	header := template.HeaderView()
	errorMessage := template.GetErrorMessage(td.Err)
	list := td.ListHandler.View(td)
	input := td.CreateHandler.View(td)
	footer := template.FooterView(td.Tab)
	tab := template.TabView(td.Tab)

	s := fmt.Sprintf("%s \n%s \n%s %s \n\n%s%s",
		header,
		list,
		input,
		errorMessage,
		tab,
		footer,
	)

	return tea.NewView(s)
}
