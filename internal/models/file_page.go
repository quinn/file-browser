package models

// FilePage represents a paginated list of file entries
type FilePage struct {
	Entries        []FileEntry
	PaginationInfo PaginationInfo
}
