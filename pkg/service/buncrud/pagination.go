package buncrud

import (
	"github.com/uptrace/bun"

	"k3mart.tech/public/go-universe/pkg/service/crud"
)

// ApplyPagination applies pagination to the query
func ApplyPagination(query *bun.SelectQuery, pagination *crud.Pagination) *bun.SelectQuery {
	if pagination != nil && pagination.Page > 0 && pagination.PageSize > 0 {
		return query.Limit(pagination.PageSize).Offset((pagination.Page - 1) * pagination.PageSize)
	}
	return query
}

func GetOffset(page, limit int) int {
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 10
	}
	return (page - 1) * limit
}
