package cursor

import (
	"k3mart.tech/public/go-universe/pkg/service/crud"
)

// CreateCompositeFilter creates a composite cursor filter for pagination
// idField: the primary key field name (e.g., "village_id", "product_id", "user_id")
// cursorData: decoded cursor information containing ID and UpdatedAt
func CreateCompositeFilter(idField string, cursorData *CursorInfo) *crud.FilterGroup {
	return &crud.FilterGroup{
		Filters: []any{
			crud.Filter{
				Field:    "cursor", // Generic field name for composite
				Operator: crud.FilterOperator("composite_gt"),
				Value: map[string]interface{}{
					"id":         cursorData.ID,
					"updated_at": cursorData.UpdatedAt,
					"id_field":   idField, // Specify exact field name
				},
			},
		},
	}
}

// CreateSortOptions creates standard sort options for cursor pagination
// idField: the primary key field name (e.g., "village_id", "product_id", "user_id")
func CreateSortOptions(idField string) []*crud.Sort {
	return []*crud.Sort{
		{Field: "updated_at", Direction: "ASC"},
		{Field: idField, Direction: "ASC"},
	}
}

// CombineFiltersWithCursor combines existing filters with cursor filter using LogicalAnd
func CombineFiltersWithCursor(existingFilters *crud.FilterGroup, cursorFilter *crud.FilterGroup) *crud.FilterGroup {
	if existingFilters == nil {
		return cursorFilter
	}

	return &crud.FilterGroup{
		Operator: crud.LogicalAnd,
		Filters: []any{
			*existingFilters,
			*cursorFilter,
		},
	}
}
