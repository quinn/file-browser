package pages

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
)

// Actions renders the queued actions page with pagination
func Actions(actionPage *models.ActionPage, statusFilter models.ActionStatus) g.Node {
	// Set view-specific pagination fields
	actionPage.PaginationInfo.BasePath = "/actions"
	if statusFilter != "" {
		actionPage.PaginationInfo.QueryParams = map[string]string{
			"status": string(statusFilter),
		}
	}

	return components.Layout(
		"Queued Actions",
		h.H1(g.Text("Queued Actions")),
		actionsNav(),
		statusFilterBar(statusFilter),
		actionsTable(actionPage),
		components.Pagination(&actionPage.PaginationInfo),
	)
}

// actionsNav renders a navigation bar with link back to browser
func actionsNav() g.Node {
	return h.Div(
		h.Class("actions-nav"),
		h.A(
			h.Href("/"),
			g.Text("← Back to File Browser"),
		),
	)
}

// statusFilterBar renders filter buttons for different statuses
func statusFilterBar(currentFilter models.ActionStatus) g.Node {
	filters := []struct {
		label  string
		status models.ActionStatus
		href   string
	}{
		{"All", "", "/actions"},
		{"Pending", models.ActionStatusPending, "/actions?status=pending"},
		{"Processing", models.ActionStatusProcessing, "/actions?status=processing"},
		{"Completed", models.ActionStatusCompleted, "/actions?status=completed"},
		{"Failed", models.ActionStatusFailed, "/actions?status=failed"},
	}

	var filterNodes []g.Node
	for _, filter := range filters {
		class := "filter-btn"
		if currentFilter == filter.status {
			class += " active"
		}

		filterNodes = append(filterNodes, h.A(
			h.Href(filter.href),
			h.Class(class),
			g.Text(filter.label),
		))
	}

	return h.Div(
		h.Class("status-filter-bar"),
		g.Group(filterNodes),
	)
}

// actionsTable renders the table of queued actions
func actionsTable(actionPage *models.ActionPage) g.Node {
	if len(actionPage.Actions) == 0 {
		return h.Div(
			h.Class("empty"),
			g.Text("No queued actions found"),
		)
	}

	rows := []g.Node{
		h.Tr(
			h.Th(g.Text("ID")),
			h.Th(g.Text("Type")),
			h.Th(g.Text("Name")),
			h.Th(g.Text("Path")),
			h.Th(g.Text("Action")),
			h.Th(g.Text("Status")),
			h.Th(g.Text("Created")),
			h.Th(g.Text("Error")),
		),
	}

	for _, action := range actionPage.Actions {
		rows = append(rows, actionRow(action))
	}

	return h.Div(
		h.Class("actions-table-container"),
		h.Table(
			h.Class("actions-table"),
			h.THead(rows[0]),
			h.TBody(g.Group(rows[1:])),
		),
	)
}

// actionRow renders a single action row
func actionRow(action models.QueuedAction) g.Node {
	itemType := "📄 File"
	if action.IsDir {
		itemType = "📁 Folder"
	}

	statusClass := "status-" + string(action.Status)

	var errorNode g.Node
	if action.Error != "" {
		errorNode = h.Span(
			h.Class("error-text"),
			g.Text(action.Error),
		)
	} else {
		errorNode = g.Text("-")
	}

	return h.Tr(
		h.Td(g.Text(fmt.Sprintf("#%d", action.ID))),
		h.Td(g.Text(itemType)),
		h.Td(
			h.Class("name-cell"),
			g.Text(action.Name),
		),
		h.Td(
			h.Class("path-cell"),
			g.Text(action.Path),
		),
		h.Td(
			h.Class("action-cell"),
			g.Text(action.Action),
		),
		h.Td(
			h.Span(
				h.Class("status-badge "+statusClass),
				g.Text(string(action.Status)),
			),
		),
		h.Td(
			h.Class("date-cell"),
			g.Text(action.CreatedAt.Format("2006-01-02 15:04:05")),
		),
		h.Td(
			h.Class("error-cell"),
			errorNode,
		),
	)
}
