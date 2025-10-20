package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// Btn creates a button element with consistent styling
func Btn(btnType, cssClass, text string, attrs ...g.Node) g.Node {
	nodeAttrs := []g.Node{
		h.Type(btnType),
		h.Class(cssClass),
		g.Text(text),
	}
	nodeAttrs = append(nodeAttrs, attrs...)
	return h.Button(nodeAttrs...)
}

// LinkButton creates a link styled as a button
func LinkButton(href, cssClass, text string) g.Node {
	return h.A(
		h.Href(href),
		h.Class(cssClass),
		g.Text(text),
	)
}
