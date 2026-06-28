package template

import (
	"fmt"

	"todo/ui/styles"
)

func GetErrorMessage(err error) string {
	errorMessage := "\n"

	if err.Error() != "" {
		errorMessage = fmt.Sprintf("\nError: %s", err)
	}

	errorMessage = styles.ErrorStyles.Render(errorMessage)

	return errorMessage
}
