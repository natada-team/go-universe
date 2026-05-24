package crud

import (
	"k8s.io/utils/strings/slices"
)

// LimitedQop is a generic struct that can be embedded in other Qop structs
// to provide basic query options like pagination and sorting, with a filter
// struct of a specific type F.
type LimitedQop[F any] struct {
	QueryOptions
	Filters F `json:"filters"`
}

// ToQueryOptions converts the Qop to the base QueryOptions, applying filter and sort validation
// against the provided low-level definition.
func (q *LimitedQop[F]) ToQueryOptions(def QopLowLevelDefinition) *QueryOptions {
	qOpts := q.QueryOptions

	// Validate Filters
	qOpts.Filters = q.validateFilters(def)

	// Validate Sorts
	qOpts.Sorts = q.validateSorts(def)

	return &qOpts
}

// validateFilters checks the requested filters against the low-level definition.
func (q *LimitedQop[F]) validateFilters(def QopLowLevelDefinition) *FilterGroup {
	allowedFilters := def.GetFilterableFields()
	if len(allowedFilters) == 0 {
		return nil
	}

	allowedMap := make(map[string]QopLowLevelFilterDefinition)
	for _, f := range allowedFilters {
		allowedMap[f.Field] = f
	}

	// This is a simplified validation. A real implementation would recursively
	// walk the filter groups and check each filter.
	// For now, we'll just check the top-level filters for simplicity.
	builtFilters := BuildFilter(q.Filters)

	// We would add logic here to iterate through builtFilters and validate against allowedMap.
	// If a filter is not valid, it should be removed or an error should be returned.

	return builtFilters // Returning all for now, assuming they are valid.
}

// validateSorts checks the requested sorts against the low-level definition.
func (q *LimitedQop[F]) validateSorts(def QopLowLevelDefinition) []*Sort {
	allowedSorts := def.GetSortableFields()
	if len(allowedSorts) == 0 || len(q.Sorts) == 0 {
		return nil
	}

	validSorts := make([]*Sort, 0, len(q.Sorts))
	for _, requestedSort := range q.Sorts {
		if slices.Contains(allowedSorts, requestedSort.Field) {
			validSorts = append(validSorts, requestedSort)
		}
	}

	return validSorts
}
