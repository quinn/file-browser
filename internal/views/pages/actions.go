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
		components.NavBar("tasks-nav",
			components.NavLink{Href: "/", Text: "← Back to File Browser"},
			components.NavLink{Href: "/actions/manage", Text: "Manage Actions"},
		),
		statusFilterBar(statusFilter),
		tasksTable(taskPage),
		components.Pagination(&taskPage.PaginationInfo),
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
		return components.EmptyState("No queued tasks found")
	}

	var rows []g.Node
	for _, task := range taskPage.Tasks {
		rows = append(rows, taskRow(task))
	}

	headers := []string{"ID", "Type", "Name", "Path", "Action", "Status", "Created", "Error"}
	return components.DataTable("tasks-table-container", "tasks-table", "", headers, rows)
}

// taskRow renders a single task row
func taskRow(task models.Task) g.Node {
	itemType := "📄 File"
	if task.IsDir {
		itemType = "📁 Folder"
	}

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
		h.Td(components.TaskStatusBadge(task.Status)),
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
