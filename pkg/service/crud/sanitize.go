package crud

import "strings"

// SanitizeFilterGroup removes filters with empty/zero values, recursively.
func SanitizeFilterGroup(fg *FilterGroup) *FilterGroup {
	if fg == nil {
		return nil
	}
	cleaned := &FilterGroup{Operator: fg.Operator}
	for _, item := range fg.Filters {
		switch v := item.(type) {
		case Filter:
			if isEmptyFilterValue(v.Value) {
				continue
			}
			cleaned.Filters = append(cleaned.Filters, v)
		case *FilterGroup:
			if sf := SanitizeFilterGroup(v); sf != nil && len(sf.Filters) > 0 {
				cleaned.Filters = append(cleaned.Filters, sf)
			}
		case FilterGroup:
			fgCopy := v
			if sf := SanitizeFilterGroup(&fgCopy); sf != nil && len(sf.Filters) > 0 {
				cleaned.Filters = append(cleaned.Filters, sf)
			}
		default:
			// Preserve unknown types
			cleaned.Filters = append(cleaned.Filters, item)
		}
	}
	if len(cleaned.Filters) == 0 {
		return nil
	}
	return cleaned
}

func isEmptyFilterValue(val any) bool {
	if val == nil {
		return true
	}
	switch t := val.(type) {
	case string:
		return strings.TrimSpace(t) == ""
	case *string:
		if t == nil {
			return true
		}
		return strings.TrimSpace(*t) == ""
	case []string:
		return len(t) == 0
	case []any:
		return len(t) == 0
	}
	return false
}
