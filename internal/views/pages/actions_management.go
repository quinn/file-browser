package pages

import (
	"fmt"
	"net/url"

	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
)

// ActionsManagement renders the actions management page
func ActionsManagement(actions []models.Action) g.Node {
	return components.Layout(
		"Manage Actions",
		components.PageHeader("Manage Actions"),
		components.NavBar(
			components.NavLink{Href: "/", Text: "File Browser"},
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
		rows = append(rows, components.ActionRow(&action, fmt.Sprintf("/actions/configure/%s", action.Code)))
	}

	headers := []string{"Icon", "Code", "Name", "Description", "Order", "Enabled", "Actions"}
	return g.Group([]g.Node{
		h.H2(g.Text("Existing Actions")),
		components.DataTable("actions-table-body", headers, rows),
	})
}

// ActionConfiguration renders the detailed configuration page for an action
func ActionConfiguration(action *models.Action, filters []models.ActionFilter, command *models.ActionCommand) g.Node {
	return components.Layout(
		fmt.Sprintf("Configure: %s", action.Name),
		components.PageHeader(fmt.Sprintf("Configure Action: %s %s", action.Icon, action.Name)),
		components.NavBar(
			components.NavLink{Href: "/", Text: "File Browser"},
			components.NavLink{Href: "/actions/manage", Text: "Manage Actions"},
		),
		h.Div(
			h.Class("action-config-container"),

			// Action basic info
			h.Div(
				h.Class("config-section"),
				h.H2(g.Text("Basic Information")),
				h.P(g.Text(action.Description)),
				h.P(g.Text(fmt.Sprintf("Code: %s", action.Code))),
			),

			// Step 1: Filters
			h.Div(
				h.Class("config-section"),
				h.H2(g.Text("Step 1: Filters")),
				h.P(g.Text("Define which files this action applies to using glob patterns.")),
				filtersSection(action.Code, filters),
			),

			// Step 2: Command
			h.Div(
				h.Class("config-section"),
				h.H2(g.Text("Step 2: Command")),
				h.P(g.Text("Configure the operation to perform on matching files.")),
				commandSection(action.Code, command),
			),
		),
	)
}

// filtersSection renders the filters configuration section
func filtersSection(actionCode string, filters []models.ActionFilter) g.Node {
	var filterRows []g.Node
	for _, filter := range filters {
		filterRows = append(filterRows, FilterRow(&filter))
	}

	return h.Div(
		h.Class("filters-section"),

		// Existing filters
		g.If(len(filters) > 0, h.Div(
			h.Class("filters-list"),
			h.Table(
				h.Class("filters-table"),
				h.THead(
					h.Tr(
						h.Th(g.Text("Order")),
						h.Th(g.Text("Type")),
						h.Th(g.Text("Glob Pattern")),
						h.Th(g.Text("Actions")),
					),
				),
				h.TBody(
					g.Attr("id", "filters-tbody"),
					g.Group(filterRows),
				),
			),
		)),
		g.If(len(filters) == 0, h.P(
			h.Class("empty-message"),
			g.Text("No filters configured. All files will be included."),
		)),

		// Add filter form
		h.Div(
			h.Class("add-filter-form"),
			h.H3(g.Text("Add Filter")),
			h.Form(
				g.Attr("hx-post", fmt.Sprintf("/api/actions/%s/filters", actionCode)),
				g.Attr("hx-target", "#filters-tbody"),
				g.Attr("hx-swap", "beforeend"),
				components.FormRow("Glob Pattern:", "glob",
					components.TextInput("glob", "glob", "e.g., *.jpg or *.png", true),
				),
				components.FormRow("Type:", "kind",
					h.Select(
						g.Attr("name", "kind"),
						g.Attr("id", "kind"),
						g.Attr("required", ""),
						h.Option(g.Attr("value", "include"), g.Attr("selected", ""), g.Text("Include")),
						h.Option(g.Attr("value", "exclude"), g.Text("Exclude")),
					),
				),
				components.FormRow("Order:", "order",
					components.NumberInput("order", "order", fmt.Sprintf("%d", len(filters)+1)),
				),
				components.Btn("submit", "btn-primary", "Add Filter"),
			),
		),
	)
}

// FilterRow renders a single filter row
func FilterRow(filter *models.ActionFilter) g.Node {
	kindClass := "filter-include"
	kindText := "Include"
	if filter.Kind == "exclude" {
		kindClass = "filter-exclude"
		kindText = "Exclude"
	}

	return h.Tr(
		g.Attr("id", fmt.Sprintf("filter-row-%s-%s", filter.ActionCode, filter.Glob)),
		h.Td(g.Text(fmt.Sprintf("%d", filter.Order))),
		h.Td(
			h.Span(h.Class(kindClass), g.Text(kindText)),
		),
		h.Td(
			h.Code(g.Text(filter.Glob)),
		),
		h.Td(
			h.Button(
				g.Attr("type", "button"),
				h.Class("btn-danger btn-small"),
				g.Attr("hx-delete", fmt.Sprintf("/api/actions/%s/filters/%s", filter.ActionCode, url.PathEscape(filter.Glob))),
				g.Attr("hx-target", fmt.Sprintf("#filter-row-%s-%s", filter.ActionCode, filter.Glob)),
				g.Attr("hx-swap", "delete"),
				g.Text("Delete"),
			),
		),
	)
}

// commandSection renders the command configuration section
func commandSection(actionCode string, command *models.ActionCommand) g.Node {
	selectedKind := "delete"
	template := ""
	if command != nil {
		selectedKind = command.Kind
		template = command.Template
	}

	return h.Div(
		h.Class("command-section"),
		h.Form(
			g.Attr("hx-post", fmt.Sprintf("/api/actions/%s/command", actionCode)),

			components.FormRow("Operation:", "kind",
				h.Select(
					g.Attr("name", "kind"),
					g.Attr("id", "kind"),
					g.Attr("required", ""),
					g.Attr("onchange", "document.getElementById('template-row').style.display = (this.value === 'delete') ? 'none' : 'flex'"),
					h.Option(
						g.Attr("value", "move"),
						g.If(selectedKind == "move", g.Attr("selected", "")),
						g.Text("Move"),
					),
					h.Option(
						g.Attr("value", "copy"),
						g.If(selectedKind == "copy", g.Attr("selected", "")),
						g.Text("Copy"),
					),
					h.Option(
						g.Attr("value", "delete"),
						g.If(selectedKind == "delete", g.Attr("selected", "")),
						g.Text("Delete"),
					),
				),
			),

			h.Div(
				g.Attr("id", "template-row"),
				h.Class("form-row"),
				g.If(selectedKind == "delete", g.Attr("style", "display: none")),
				h.Label(
					g.Attr("for", "template"),
					g.Text("Template:"),
				),
				h.Div(
					h.Class("form-input"),
					h.Textarea(
						g.Attr("name", "template"),
						g.Attr("id", "template"),
						g.Attr("rows", "4"),
						g.Attr("placeholder", "e.g., {{ .Year }}/{{ printf \"%02d\" .Month }}/{{ .OriginalName }}"),
						g.Text(template),
					),
					h.Small(
						h.Class("help-text"),
						g.Text("Use Go template syntax. Available: .OriginalName, .BaseName, .Extension, .Year, .Month, .Day, .Metadata.* See docs for details."),
					),
				),
			),

			components.Btn("submit", "btn-primary", "Save Command"),
		),
	)
}
