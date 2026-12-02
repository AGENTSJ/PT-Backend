// Package core holds small types shared by all features.
package core

// DefaultPageLimit is the page size when the client sends no limit.
const DefaultPageLimit = 30

// PageRequest is the paging part of a list request, from ?page=&limit=.
// Embed it in the endpoint's request struct, start from NewPageRequest() so
// missing parameters keep their defaults, then httpx.DecodeQuery and
// validate.Struct as usual.
type PageRequest struct {
	Page  int `json:"page"  validate:"min=1"`
	Limit int `json:"limit" validate:"min=1,max=1000"`
}

// NewPageRequest returns the first page with the default limit.
func NewPageRequest() PageRequest {
	return PageRequest{Page: 1, Limit: DefaultPageLimit}
}

// Offset is how many records come before this page.
func (p PageRequest) Offset() int {
	return (p.Page - 1) * p.Limit
}

// PaginatedResponse is one page of records and where it sits in the whole
// result.
type PaginatedResponse[T any] struct {
	Items []T            `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

type PaginationMeta struct {
	Page         int `json:"page"`
	Limit        int `json:"limit"`
	TotalPages   int `json:"totalPages"`
	TotalRecords int `json:"totalRecords"`
}

// NewPaginatedResponse wraps items, the page p asked for, out of total
// matching records.
func NewPaginatedResponse[T any](items []T, p PageRequest, total int) *PaginatedResponse[T] {
	if items == nil {
		items = []T{} // encode as [], not null
	}
	return &PaginatedResponse[T]{
		Items: items,
		Meta: PaginationMeta{
			Page:         p.Page,
			Limit:        p.Limit,
			TotalPages:   (total + p.Limit - 1) / p.Limit,
			TotalRecords: total,
		},
	}
}
