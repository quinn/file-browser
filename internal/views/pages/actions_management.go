package pages

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
)

// ActionsManagement renders the actions management page
func ActionsManagement(actions []models.Action) g.Node {
	return components.Layout(
		"Manage Actions",
		h.H1(g.Text("Manage Actions")),
		components.NavBar("actions-nav",
			components.NavLink{Href: "/", Text: "← Back to File Browser"},
			components.NavLink{Href: "/tasks", Text: "View Tasks"},
		),
		h.P(g.Text("Configure the actions that can be performed on files and folders.")),
		createActionForm(),
		actionsManagementTable(actions),
	)
}

// createActionForm renders the form to create a new action
func createActionForm() g.Node {
	return h.Div(
		h.Class("create-action-form"),
		h.H2(g.Text("Create New Action")),
		h.Form(
			g.Attr("hx-post", "/api/actions"),
			g.Attr("hx-target", "#actions-table-body"),
			g.Attr("hx-swap", "afterbegin"),
			components.FormRow("Code:", "code",
				components.TextInput("code", "code", "e.g., compress", true),
			),
			components.FormRow("Name:", "name",
				components.TextInput("name", "name", "e.g., Compress", true),
			),
			components.FormRow("Description:", "description",
				components.TextInput("description", "description", "Description of what this action does", false),
			),
			components.FormRow("Icon:", "icon",
				components.TextInput("icon", "icon", "e.g., 🗜️", false),
			),
			components.FormRow("Order:", "order",
				components.NumberInput("order", "order", "0"),
			),
			components.FormRow("Enabled:", "enabled",
				components.Checkbox("enabled", "enabled", "true", true),
			),
			components.Btn("submit", "btn-primary", "Create Action"),
		),
	)
}

// actionsManagementTable renders the table of actions
func actionsManagementTable(actions []models.Action) g.Node {
	if len(actions) == 0 {
		return components.EmptyState("No actions found")
	}

	var rows []g.Node
	for _, action := range actions {
		rows = append(rows, components.ActionRow(&action))
	}

	headers := []string{"Icon", "Code", "Name", "Description", "Order", "Enabled", "Actions"}
	return h.Div(
		h.Class("actions-management-table-container"),
		h.H2(g.Text("Existing Actions")),
		components.DataTable("", "actions-management-table", "actions-table-body", headers, rows),
	)
}
