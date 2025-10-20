package components

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
)

// TaskStatusBadge renders a status badge for a queued task
func TaskStatusBadge(taskStatus models.TaskStatus) g.Node {
	statusClass := fmt.Sprintf("status-%s", taskStatus)

	return Div(
		Class("action-select"),
		Span(
			Class("status-badge "+statusClass),
			g.Text(string(taskStatus)),
		),
	)
}
