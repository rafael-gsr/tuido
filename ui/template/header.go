package template

import (
	"fmt"

	"todo/ui/styles"
)

func HeaderView() string {
	title := styles.TitleStyles.Render("TuiDo")
	subtitle := styles.SubtitleStyles.Render("Your Tui for TODO list")

	return fmt.Sprintf("\n%s\n%s\n", title, subtitle)
}
