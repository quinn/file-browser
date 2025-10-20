package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// NavLink represents a navigation link
type NavLink struct {
	Href string
	Text string
}

// PageHeader renders a page header with title
func PageHeader(title string) g.Node {
	return h.Div(
		h.Class("page-header"),
		h.H1(g.Text(title)),
	)
}

// NavBar renders a simple navigation bar with links separated by pipes
func NavBar(links ...NavLink) g.Node {
	var navNodes []g.Node
	for i, link := range links {
		if i > 0 {
			navNodes = append(navNodes, h.Span(h.Class("nav-separator"), g.Text(" | ")))
		}
		navNodes = append(navNodes, h.A(
			h.Href(link.Href),
			g.Text(link.Text),
		))
	}

	return h.Div(
		h.Class("page-nav"),
		g.Group(navNodes),
	)
}
