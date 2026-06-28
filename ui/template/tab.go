package template

import (
	"todo/application/constants"
	"todo/ui/styles"
)

func TabView(t constants.Tab) string {
	switch t {

	case constants.CreateTab:
		return styles.CreateTabStyles.Render(string(t))

	case constants.ListTab:

		return styles.ListTabStyles.Render(string(t))
	}

	return ""
}
