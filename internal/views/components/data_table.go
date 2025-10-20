package components

import (
	g "github.com/maragudk/gomponents"
	h "github.com/maragudk/gomponents/html"
)

// DataTable renders a table with consistent shared styling
// tbodyID: Optional ID for the tbody element (for HTMX targets)
// headers: List of header text strings
// rows: List of row nodes (typically h.Tr elements)
func DataTable(tbodyID string, headers []string, rows []g.Node) g.Node {
	// Build header row
	var headerCells []g.Node
	for _, header := range headers {
		headerCells = append(headerCells, h.Th(g.Text(header)))
	}

	// Build tbody attributes
	tbodyAttrs := []g.Node{g.Group(rows)}
	if tbodyID != "" {
		tbodyAttrs = append([]g.Node{h.ID(tbodyID)}, tbodyAttrs...)
	}

	return h.Div(
		h.Class("data-table-container"),
		h.Table(
			h.Class("data-table"),
			h.THead(h.Tr(g.Group(headerCells))),
			h.TBody(tbodyAttrs...),
		),
	)
}
