package pages

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/views/components"
)

func ErrorPage(err error) g.Node {
	return components.Layout(
		"Error",
		h.H1(g.Text("Error")),
		h.P(g.Text(err.Error())),
		h.A(
			h.Href("/"),
			g.Text("Back to File Browser"),
		),
	)
}
