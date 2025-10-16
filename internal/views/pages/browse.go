package pages

import (
	"os"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/views/components"
)

// Browse renders the file browser page
func Browse(currentPath string, absolutePath string, entries []os.DirEntry) g.Node {
	return components.Layout(
		"File Browser - "+currentPath,
		H1(g.Text("File Browser")),
		components.Breadcrumb(currentPath),
		components.FileList(currentPath, absolutePath, entries),
	)
}
