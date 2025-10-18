package components

import (
	"strings"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
)

// Breadcrumb renders the breadcrumb navigation for a path
func Breadcrumb(currentPath string) g.Node {
	parts := strings.Split(strings.Trim(currentPath, "/"), "/")
	var breadcrumbs []g.Node

	// Root link
	breadcrumbs = append(breadcrumbs, A(Href("/"), g.Text("🏠 Root")))

	// Build path incrementally
	var accumulatedPath []string
	for i, part := range parts {
		if part == "" {
			continue
		}
		accumulatedPath = append(accumulatedPath, part)
		breadcrumbs = append(breadcrumbs, g.Text(" / "))
		if i == len(parts)-1 {
			breadcrumbs = append(breadcrumbs, Strong(g.Text(part)))
		} else {
			breadcrumbs = append(breadcrumbs, A(Href("/browse/"+strings.Join(accumulatedPath, "/")), g.Text(part)))
		}
	}

	return Div(
		Class("breadcrumb"),
		g.Group(breadcrumbs),
	)
}
