package components

import (
	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"go.quinn.io/ccf/assets"
)

// Layout creates the base HTML structure for all pages
func Layout(title string, content ...g.Node) g.Node {
	return Doctype(
		HTML(
			Lang("en"),
			Head(
				Meta(Charset("utf-8")),
				Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
				TitleEl(g.Text(title)),
				Link(Rel("stylesheet"), Href(assets.Path("colors.css"))),
				Link(Rel("stylesheet"), Href(assets.Path("styles.css"))),
			),
			Body(
				Div(
					Class("container"),
					g.Group(content),
				),
				Script(Src(assets.Path("script.js"))),
				Script(Src(assets.Path("toast.js"))),
				Script(Src(assets.Path("htmx.js"))),
			),
		),
	)
}
