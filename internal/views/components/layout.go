package components

import (
	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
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
				StyleEl(g.Raw(Styles)),
			),
			Body(
				Div(
					Class("container"),
					g.Group(content),
				),
				Script(g.Raw(ActionScript)),
			),
		),
	)
}
