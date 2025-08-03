package dto

type PaginationMeta struct {
	TotalCount  int64 `json:"total_count"`
	CurrentPage int   `json:"current_page"`
	Limit       int   `json:"limit"`
	HasNextPage bool  `json:"has_next_page"`
}

type PaginatedResult[T any] struct {
	Data []T            `json:"data"`
	Meta PaginationMeta `json:"meta"`
}
