package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// EmptyState renders an empty state message with consistent styling
func EmptyState(message string) g.Node {
	return h.Div(
		h.Class("empty"),
		g.Text(message),
	)
}
