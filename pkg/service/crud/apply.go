package crud

import "errors"

// ApplySmartFiltersAndPagination sanitizes filters and applies pagination defaults.
// If forceFirstPageWhenFiltered is true and effective filters remain after sanitization,
// this will set opts.Pagination.Page = 1 to avoid offset pagination beyond first page.
func ApplySmartFiltersAndPagination(opts *QueryOptions, primaryKey string) error {
	if opts == nil {
		return nil
	}

	// Sanitize filters first
	if opts.Filters != nil {
		if sf := SanitizeFilterGroup(opts.Filters); sf != nil {
			opts.Filters = sf
		} else if opts.Pagination != nil && opts.Pagination.Cursor != nil && *opts.Pagination.Cursor != "" {
			return errors.New("cursor pagination cannot combined filters")
		} else {
			opts.Filters = nil
		}
	}

	// Auto-enable withDeleted when cursor is present (apigw workaround)
	if opts.Pagination != nil && opts.Pagination.Cursor != nil && *opts.Pagination.Cursor != "" {
		opts.Pagination.WithDeleted = true
	}

	// Apply cursor pagination defaults
	// This will add cursor filter and combine with existing filters using AND
	return ApplyCursorPaginationDefaults(opts, primaryKey)
}
