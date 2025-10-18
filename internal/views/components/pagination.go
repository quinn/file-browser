package components

import (
	"fmt"
	"net/url"
	"strconv"

	g "github.com/maragudk/gomponents"
	. "github.com/maragudk/gomponents/html"
	"quinn.io/file-browser/internal/models"
)

// Pagination renders pagination controls
func Pagination(info *models.PaginationInfo) g.Node {
	if info.TotalPages <= 1 {
		return g.Group(nil)
	}

	var paginationNodes []g.Node

	// Info text
	start := (info.CurrentPage-1)*info.ItemsPerPage + 1
	end := start + info.ItemsShown - 1
	infoText := fmt.Sprintf("Showing %d-%d of %d items", start, end, info.TotalCount)

	paginationNodes = append(paginationNodes, Div(
		Class("pagination-info"),
		g.Text(infoText),
	))

	// Page buttons
	var pageButtons []g.Node

	// Previous button
	if info.CurrentPage > 1 {
		pageButtons = append(pageButtons, A(
			Href(buildPaginationURL(info, info.CurrentPage-1)),
			Class("page-btn"),
			g.Text("« Previous"),
		))
	}

	// Page numbers
	startPage := max(1, info.CurrentPage-2)
	endPage := min(info.TotalPages, info.CurrentPage+2)

	if startPage > 1 {
		pageButtons = append(pageButtons, A(
			Href(buildPaginationURL(info, 1)),
			Class("page-btn"),
			g.Text("1"),
		))
		if startPage > 2 {
			pageButtons = append(pageButtons, Span(
				Class("page-ellipsis"),
				g.Text("..."),
			))
		}
	}

	for i := startPage; i <= endPage; i++ {
		class := "page-btn"
		if i == info.CurrentPage {
			class += " active"
		}
		pageButtons = append(pageButtons, A(
			Href(buildPaginationURL(info, i)),
			Class(class),
			g.Text(strconv.Itoa(i)),
		))
	}

	if endPage < info.TotalPages {
		if endPage < info.TotalPages-1 {
			pageButtons = append(pageButtons, Span(
				Class("page-ellipsis"),
				g.Text("..."),
			))
		}
		pageButtons = append(pageButtons, A(
			Href(buildPaginationURL(info, info.TotalPages)),
			Class("page-btn"),
			g.Text(strconv.Itoa(info.TotalPages)),
		))
	}

	// Next button
	if info.CurrentPage < info.TotalPages {
		pageButtons = append(pageButtons, A(
			Href(buildPaginationURL(info, info.CurrentPage+1)),
			Class("page-btn"),
			g.Text("Next »"),
		))
	}

	paginationNodes = append(paginationNodes, Div(
		Class("pagination-controls"),
		g.Group(pageButtons),
	))

	return Div(
		Class("pagination"),
		g.Group(paginationNodes),
	)
}

// buildPaginationURL constructs URL with page number and query parameters
func buildPaginationURL(info *models.PaginationInfo, page int) string {
	u := &url.URL{
		Path: info.BasePath,
	}

	q := url.Values{}
	q.Set("page", strconv.Itoa(page))

	// Add any additional query parameters
	for key, value := range info.QueryParams {
		q.Set(key, value)
	}

	u.RawQuery = q.Encode()
	return u.String()
}

// Helper functions
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
