package views

import (
	"fmt"
	"slices"

	"todo/application/constants"
	"todo/presentation/todo"
	"todo/ui/styles"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type ListHandler struct{}

func GetStyle(selected bool, hovered bool) lipgloss.Style {
	if hovered {
		return styles.FocusedListItemStyles
	}

	if selected {
		return styles.SelectedListItemStyles
	}

	return styles.UnfocusedListItemStyles
}

func (ListHandler) View(td todo.Todo) string {
	title := "List"

	if len(td.List) == 0 {
		empty := "== empty =="

		isListFocused := td.Tab == constants.ListTab
		if isListFocused {
			empty = styles.FocusedListItemStyles.Render(empty)
		} else {
			empty = styles.EmptyListStyles.Render(empty)
		}

		return fmt.Sprintf("%s \n%s\n", title, empty)
	}

	list := ""
	for i, item := range td.List {
		isSelected := false
		isHovered := false

		selected := "[ ]"
		if item.Selected {
			selected = "[X]"
			isSelected = true
		}

		cursor := " "
		if td.Tab == constants.ListTab && td.Cursor == i {
			cursor = ">"
			isHovered = true
		}

		line := fmt.Sprintf("%s - %s %s", cursor, selected, item.Label)
		line = GetStyle(isSelected, isHovered).Render(line)
		list = fmt.Sprintf("%s\n %s", list, line)
	}

	s := fmt.Sprintf("%s %s\n", title, list)

	return s
}

func (ListHandler) Update(td todo.Todo, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m := msg.(type) {
	case tea.KeyPressMsg:
		switch m.String() {
		case "q":
			return td, tea.Quit

		case "k":
			if td.Cursor > 0 {
				td.Cursor--
			}
			return td, nil

		case "j":
			if td.Cursor < len(td.List)-1 {
				td.Cursor++
			}
			return td, nil

		case "space", "enter":
			if len(td.List) > 0 {
				td.List[td.Cursor].Selected = !td.List[td.Cursor].Selected
			}
			return td, nil

		case "d":
			if len(td.List) > 0 {
				td.List = slices.Delete(td.List, td.Cursor, td.Cursor+1)
			}
			return td, nil

		case "}":
			td.Cursor = len(td.List) - 1
			return td, nil

		case "{":
			td.Cursor = 0
			return td, nil

		}
	}

	return td, nil
}
