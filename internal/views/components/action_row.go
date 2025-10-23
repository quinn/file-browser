package components

import (
	"fmt"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
)

// ActionRow renders a single action row in the management table
func ActionRow(action *models.Action, configureURL string) g.Node {
	enabledClass := "toggle-disabled"
	enabledText := "Disabled"
	if action.Enabled {
		enabledClass = "toggle-enabled"
		enabledText = "Enabled"
	}

	return Tr(
		g.Attr("id", fmt.Sprintf("action-row-%s", action.Code)),
		Td(
			Class("icon-cell"),
			g.Text(action.Icon),
		),
		Td(
			Class("code-cell"),
			g.Text(action.Code),
		),
		Td(
			Class("name-cell"),
			g.Text(action.Name),
		),
		Td(
			Class("description-cell"),
			g.Text(action.Description),
		),
		Td(
			Class("order-cell"),
			g.Text(fmt.Sprintf("%d", action.Order)),
		),
		Td(
			Class("enabled-cell"),
			Button(
				Type("button"),
				Class("toggle-btn "+enabledClass),
				g.Attr("hx-post", fmt.Sprintf("/api/actions/%s/toggle", action.Code)),
				g.Attr("hx-swap", "outerHTML"),
				g.Attr("hx-target", fmt.Sprintf("#action-row-%s", action.Code)),
				g.Text(enabledText),
			),
		),
		Td(
			Class("actions-cell"),
			A(
				Href(configureURL),
				Class("btn-secondary btn-small"),
				g.Text("Configure"),
			),
			Button(
				Type("button"),
				Class("btn-danger btn-small"),
				g.Attr("hx-delete", fmt.Sprintf("/api/actions/%s", action.Code)),
				g.Attr("hx-confirm", fmt.Sprintf("Are you sure you want to delete the '%s' action?", action.Name)),
				g.Attr("hx-target", fmt.Sprintf("#action-row-%s", action.Code)),
				g.Attr("hx-swap", "delete"),
				g.Text("Delete"),
			),
		),
	)
}
