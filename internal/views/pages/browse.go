package pages

import (
	g "github.com/maragudk/gomponents"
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
		components.PageHeader("File Browser"),
		components.NavBar(
			components.NavLink{Href: "/tasks", Text: "View Tasks"},
			components.NavLink{Href: "/actions/manage", Text: "Manage Actions"},
		),
		components.Breadcrumb(currentPath),
		components.FileList(currentPath, filePage.Entries),
		components.Pagination(&filePage.PaginationInfo),
	)
}
