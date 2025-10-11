package pagination

import "strconv"

const (
	DefaultPage           = 1
	DefaultSmallPageSize  = 10
	DefaultMediumPageSize = 50
	DefaultLargePageSize  = 100
	MaxPageSize           = 1000
)

type Pagination struct {
	Page     int
	PageSize int
}

func PreparePaginationData(pageStr, pageSizeStr string) *Pagination {
	page := DefaultPage
	pageSize := DefaultSmallPageSize

	if pageStr != "" {
		if pageInt, err := strconv.Atoi(pageStr); err == nil && pageInt > 0 {
			page = pageInt
		}
	}

	if pageSizeStr != "" {
		if pageSizeInt, err := strconv.Atoi(pageSizeStr); err == nil && pageSizeInt > 0 {
			pageSize = pageSizeInt
		}
	}

	return &Pagination{
		Page:     page,
		PageSize: pageSize,
	}
}
