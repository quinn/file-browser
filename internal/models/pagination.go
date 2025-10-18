package models

// PaginationInfo contains generic pagination information
type PaginationInfo struct {
	CurrentPage  int
	TotalPages   int
	TotalCount   int64
	ItemsPerPage int
	ItemsShown   int // Number of items actually shown on current page
	BasePath     string
	QueryParams  map[string]string // Additional query parameters to preserve
}
