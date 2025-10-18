package pages

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
	"quinn.io/file-browser/internal/views/components"
)

// Browse renders the file browser page
func Browse(currentPath string, filePage *models.FilePage) g.Node {
	// Set view-specific pagination fields
	basePath := "/browse"
	if currentPath != "" {
		basePath = "/browse/" + currentPath
	} else {
		basePath = "/"
	}
	filePage.PaginationInfo.BasePath = basePath

	return components.Layout(
		"File Browser - "+currentPath,
		h.Div(
			h.Class("page-header"),
			h.H1(g.Text("File Browser")),
			h.A(
				h.Href("/actions"),
				h.Class("actions-link"),
				g.Text("📋 View Queued Actions"),
			),
		),
		components.Breadcrumb(currentPath),
		components.FileList(currentPath, filePage.Entries),
		components.Pagination(&filePage.PaginationInfo),
	)
}
