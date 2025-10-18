package components

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
)

// ActionStatusBadge renders a status badge for a queued action
func ActionStatusBadge(action *models.QueuedAction) g.Node {
	statusClass := fmt.Sprintf("status-%s", action.Status)
	
	return Div(
		Class("action-select"),
		Span(
			Class("status-badge "+statusClass),
			g.Text(string(action.Status)),
		),
	)
}
