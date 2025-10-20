package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// NavLink represents a navigation link
type NavLink struct {
	Href  string
	Text  string
	Class string
}

// PageHeader renders a page header with title and optional action links
func PageHeader(title string, links ...NavLink) g.Node {
	headerContent := []g.Node{
		h.H1(g.Text(title)),
	}

	if len(links) > 0 {
		var linkNodes []g.Node
		for _, link := range links {
			class := link.Class
			if class == "" {
				class = "actions-link"
			}
			linkNodes = append(linkNodes, h.A(
				h.Href(link.Href),
				h.Class(class),
				g.Text(link.Text),
			))
		}
		headerContent = append(headerContent, h.Div(
			h.Class("header-links"),
			g.Group(linkNodes),
		))
	}

	return h.Div(
		h.Class("page-header"),
		g.Group(headerContent),
	)
}

// NavBar renders a simple navigation bar with links separated by pipes
func NavBar(cssClass string, links ...NavLink) g.Node {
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
		h.Class(cssClass),
		g.Group(navNodes),
	)
}
