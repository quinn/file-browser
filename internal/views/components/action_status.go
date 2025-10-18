package components

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
)

// ActionStatusBadge renders a status badge for a queued action
func ActionStatusBadge(actionStatus models.ActionStatus) g.Node {
	statusClass := fmt.Sprintf("status-%s", actionStatus)

	return Div(
		Class("action-select"),
		Span(
			Class("status-badge "+statusClass),
			g.Text(string(actionStatus)),
		),
	)
}
