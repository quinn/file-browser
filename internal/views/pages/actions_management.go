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
		actionsManagementNav(),
		h.P(g.Text("Configure the actions that can be performed on files and folders.")),
		createActionForm(),
		actionsManagementTable(actions),
	)
}

// actionsManagementNav renders navigation
func actionsManagementNav() g.Node {
	return h.Div(
		h.Class("actions-nav"),
		h.A(
			h.Href("/"),
			g.Text("← Back to File Browser"),
		),
		h.Span(h.Class("nav-separator"), g.Text(" | ")),
		h.A(
			h.Href("/tasks"),
			g.Text("View Tasks"),
		),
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
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("code"), g.Text("Code:")),
				h.Input(
					h.Type("text"),
					h.Name("code"),
					h.ID("code"),
					h.Required(),
					h.Placeholder("e.g., compress"),
				),
			),
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("name"), g.Text("Name:")),
				h.Input(
					h.Type("text"),
					h.Name("name"),
					h.ID("name"),
					h.Required(),
					h.Placeholder("e.g., Compress"),
				),
			),
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("description"), g.Text("Description:")),
				h.Input(
					h.Type("text"),
					h.Name("description"),
					h.ID("description"),
					h.Placeholder("Description of what this action does"),
				),
			),
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("icon"), g.Text("Icon:")),
				h.Input(
					h.Type("text"),
					h.Name("icon"),
					h.ID("icon"),
					h.Placeholder("e.g., 🗜️"),
				),
			),
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("order"), g.Text("Order:")),
				h.Input(
					h.Type("number"),
					h.Name("order"),
					h.ID("order"),
					h.Value("0"),
				),
			),
			h.Div(
				h.Class("form-row"),
				h.Label(h.For("enabled"), g.Text("Enabled:")),
				h.Input(
					h.Type("checkbox"),
					h.Name("enabled"),
					h.ID("enabled"),
					h.Value("true"),
					h.Checked(),
				),
			),
			h.Button(
				h.Type("submit"),
				h.Class("btn-primary"),
				g.Text("Create Action"),
			),
		),
	)
}

// actionsManagementTable renders the table of actions
func actionsManagementTable(actions []models.Action) g.Node {
	if len(actions) == 0 {
		return h.Div(
			h.Class("empty"),
			g.Text("No actions found"),
		)
	}

	rows := []g.Node{
		h.Tr(
			h.Th(g.Text("Icon")),
			h.Th(g.Text("Code")),
			h.Th(g.Text("Name")),
			h.Th(g.Text("Description")),
			h.Th(g.Text("Order")),
			h.Th(g.Text("Enabled")),
			h.Th(g.Text("Actions")),
		),
	}

	for _, action := range actions {
		rows = append(rows, components.ActionRow(&action))
	}

	return h.Div(
		h.Class("actions-management-table-container"),
		h.H2(g.Text("Existing Actions")),
		h.Table(
			h.Class("actions-management-table"),
			h.THead(rows[0]),
			h.TBody(
				h.ID("actions-table-body"),
				g.Group(rows[1:]),
			),
		),
	)
}
