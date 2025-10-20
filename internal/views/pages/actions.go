package pages

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
)

// Tasks renders the queued tasks page with pagination
func Tasks(taskPage *models.TaskPage, statusFilter models.TaskStatus) g.Node {
	// Set view-specific pagination fields
	taskPage.PaginationInfo.BasePath = "/tasks"
	if statusFilter != "" {
		taskPage.PaginationInfo.QueryParams = map[string]string{
			"status": string(statusFilter),
		}
	}

	return components.Layout(
		"Queued Tasks",
		h.H1(g.Text("Queued Tasks")),
		tasksNav(),
		statusFilterBar(statusFilter),
		tasksTable(taskPage),
		components.Pagination(&taskPage.PaginationInfo),
	)
}

// tasksNav renders a navigation bar with link back to browser
func tasksNav() g.Node {
	return h.Div(
		h.Class("tasks-nav"),
		h.A(
			h.Href("/"),
			g.Text("← Back to File Browser"),
		),
		h.Span(h.Class("nav-separator"), g.Text(" | ")),
		h.A(
			h.Href("/actions/manage"),
			g.Text("Manage Actions"),
		),
	)
}

// statusFilterBar renders filter buttons for different statuses
func statusFilterBar(currentFilter models.TaskStatus) g.Node {
	filters := []struct {
		label  string
		status models.TaskStatus
		href   string
	}{
		{"All", "", "/tasks"},
		{"Pending", models.TaskStatusPending, "/tasks?status=pending"},
		{"Processing", models.TaskStatusProcessing, "/tasks?status=processing"},
		{"Completed", models.TaskStatusCompleted, "/tasks?status=completed"},
		{"Failed", models.TaskStatusFailed, "/tasks?status=failed"},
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

// tasksTable renders the table of queued tasks
func tasksTable(taskPage *models.TaskPage) g.Node {
	if len(taskPage.Tasks) == 0 {
		return h.Div(
			h.Class("empty"),
			g.Text("No queued tasks found"),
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

	for _, task := range taskPage.Tasks {
		rows = append(rows, taskRow(task))
	}

	return h.Div(
		h.Class("tasks-table-container"),
		h.Table(
			h.Class("tasks-table"),
			h.THead(rows[0]),
			h.TBody(g.Group(rows[1:])),
		),
	)
}

// taskRow renders a single task row
func taskRow(task models.Task) g.Node {
	itemType := "📄 File"
	if task.IsDir {
		itemType = "📁 Folder"
	}

	statusClass := "status-" + string(task.Status)

	var errorNode g.Node
	if task.Error != "" {
		errorNode = h.Span(
			h.Class("error-text"),
			g.Text(task.Error),
		)
	} else {
		errorNode = g.Text("-")
	}

	return h.Tr(
		h.Td(g.Text(fmt.Sprintf("#%d", task.ID))),
		h.Td(g.Text(itemType)),
		h.Td(
			h.Class("name-cell"),
			g.Text(task.Name),
		),
		h.Td(
			h.Class("path-cell"),
			g.Text(task.Path),
		),
		h.Td(
			h.Class("action-cell"),
			g.Text(task.ActionCode),
		),
		h.Td(
			h.Span(
				h.Class("status-badge "+statusClass),
				g.Text(string(task.Status)),
			),
		),
		h.Td(
			h.Class("date-cell"),
			g.Text(task.CreatedAt.Format("2006-01-02 15:04:05")),
		),
		h.Td(
			h.Class("error-cell"),
			errorNode,
		),
	)
}
