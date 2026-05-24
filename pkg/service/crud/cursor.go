package crud

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// CursorInfo represents the cursor information for pagination
type CursorInfo struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
}

// EncodeCursor encodes cursor information to base64 string
func EncodeCursor(id string, updatedAt time.Time) (string, error) {
	cursorInfo := CursorInfo{
		ID:        id,
		UpdatedAt: updatedAt,
	}

	jsonBytes, err := json.Marshal(cursorInfo)
	if err != nil {
		return "", fmt.Errorf("failed to marshal cursor JSON: %w", err)
	}

	return base64.StdEncoding.EncodeToString(jsonBytes), nil
}

// DecodeCursor decodes base64 cursor string to cursor information
func DecodeCursor(encodedCursor string) (*CursorInfo, error) {
	if encodedCursor == "" {
		return nil, fmt.Errorf("empty cursor")
	}

	jsonBytes, err := base64.StdEncoding.DecodeString(encodedCursor)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64 cursor: %w", err)
	}

	var cursor CursorInfo
	err = json.Unmarshal(jsonBytes, &cursor)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal cursor JSON: %w", err)
	}

	return &cursor, nil
}

// CreateCompositeFilter creates a composite cursor filter for pagination
// idField: the primary key field name (e.g., "village_id", "product_id", "user_id")
// cursorData: decoded cursor information containing ID and UpdatedAt
func CreateCompositeFilter(idField string, cursorData *CursorInfo) *FilterGroup {
	return &FilterGroup{
		Filters: []any{
			Filter{
				Field:    "cursor", // Generic field name for composite
				Operator: FilterOperator("composite_gt"),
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
func CreateSortOptions(idField string) []*Sort {
	return []*Sort{
		{Field: "updated_at", Direction: "ASC"},
		{Field: idField, Direction: "ASC"},
	}
}

// CombineFiltersWithCursor combines existing filters with cursor filter using LogicalAnd
func CombineFiltersWithCursor(existingFilters *FilterGroup, cursorFilter *FilterGroup) *FilterGroup {
	if existingFilters == nil {
		return cursorFilter
	}

	return &FilterGroup{
		Operator: LogicalAnd,
		Filters: []any{
			existingFilters,
			cursorFilter,
		},
	}
}

// ApplyCursorPagination applies cursor pagination to QueryOptions
// This is a convenience method that handles cursor decoding and filter creation
func (q *QueryOptions) ApplyCursorPagination(idField string) error {
	if q.Pagination == nil || q.Pagination.Cursor == nil || *q.Pagination.Cursor == "" {
		// No cursor, use regular pagination
		return nil
	}

	// Decode cursor
	cursorData, err := DecodeCursor(*q.Pagination.Cursor)
	if err != nil {
		return fmt.Errorf("failed to decode cursor: %w", err)
	}

	// Set cursor-specific sorting
	q.Sorts = CreateSortOptions(idField)

	// Reset page to 1 when using cursor pagination
	// Cursor pagination uses WHERE filter, not OFFSET
	// Setting page=1 ensures OFFSET=0 in the query
	q.Pagination.Page = 1

	// Create cursor filter
	cursorFilter := CreateCompositeFilter(idField, cursorData)

	// Combine with existing filters using AND operator
	if q.Filters != nil {
		// Flatten: merge existing filters with cursor filter into single AND group
		// This avoids nested parentheses in SQL
		existingFilters := q.Filters.Filters
		if existingFilters == nil {
			existingFilters = []any{}
		}

		// Merge all filters into a single AND group
		q.Filters = &FilterGroup{
			Operator: LogicalAnd,
			Filters:  append(existingFilters, cursorFilter.Filters...),
		}
	} else {
		// If no existing filters, just use cursor filter
		q.Filters = cursorFilter
	}

	return nil
}

// ApplyCursorPaginationDefaults applies cursor pagination defaults to QueryOptions
func ApplyCursorPaginationDefaults(options *QueryOptions, idFieldName string) error {
	// Set default values
	const (
		defaultPageSize = 10
		maxPageSize     = 100
	)

	// Ensure pagination is set with default values
	if options.Pagination == nil {
		options.Pagination = &Pagination{
			Page:      1,
			PageSize:  defaultPageSize,
			WithCount: true,
		}
	} else {
		// Always enable count for proper hasNext calculation
		options.Pagination.WithCount = true

		// Set default page size if not provided
		if options.Pagination.PageSize <= 0 {
			options.Pagination.PageSize = defaultPageSize
		}

		// Enforce max page size
		if options.Pagination.PageSize > maxPageSize {
			options.Pagination.PageSize = maxPageSize
		}

		// Set default page if not provided
		if options.Pagination.Page <= 0 {
			options.Pagination.Page = 1
		}
	}

	if len(options.Sorts) == 0 {
		// Default sort by provided field or created_at DESC if no sorts provided
		defaultSortField := "created_at"
		// if idFieldName != "" && idFieldName != "id" {
		// Use the provided field as default sort (e.g., "product_name")
		// defaultSortField = idFieldName
		// }
		options.Sorts = []*Sort{
			{Field: defaultSortField, Direction: "DESC"},
		}
	}

	// Apply cursor pagination using the convenience method
	if err := options.ApplyCursorPagination(idFieldName); err != nil {
		return fmt.Errorf("failed to apply cursor pagination: %w", err)
	}

	return nil
}

// GenerateNextCursor generates nextCursor from the last item in results
// Uses reflection to automatically find ID field and UpdatedAt from any entity type
// Always generates cursor if items exist, allowing for dynamic data fetching
func GenerateNextCursor[T any](items []T, pagination PaginationResult, idFieldName string) (*string, error) {
	if len(items) == 0 {
		return nil, nil
	}

	lastItem := items[len(items)-1]

	// Use reflection to get ID field value
	itemValue := reflect.ValueOf(lastItem)
	if itemValue.Kind() == reflect.Ptr {
		itemValue = itemValue.Elem()
	}

	// Try multiple strategies to find the ID field
	var idValue string
	var found bool

	// Strategy 1: Try exact field name match (snake_case to PascalCase)
	pascalFieldName := toPascalCase(idFieldName)
	if idField := itemValue.FieldByName(pascalFieldName); idField.IsValid() {
		idValue = getStringValue(idField)
		found = true
	}

	// Strategy 2: If not found, iterate through all fields to find ID field
	if !found {
		itemType := itemValue.Type()
		for i := 0; i < itemValue.NumField(); i++ {
			field := itemValue.Field(i)
			fieldType := itemType.Field(i)

			// Check bun tag for database field name
			if bunTag := fieldType.Tag.Get("bun"); bunTag != "" {
				// Extract field name from bun tag (e.g., "village_id,pk" -> "village_id")
				tagParts := strings.Split(bunTag, ",")
				if len(tagParts) > 0 && tagParts[0] == idFieldName {
					idValue = getStringValue(field)
					found = true
					break
				}
			}

			// Fallback: check if field name matches converted name
			if strings.EqualFold(fieldType.Name, pascalFieldName) {
				idValue = getStringValue(field)
				found = true
				break
			}
		}
	}

	if !found {
		return nil, fmt.Errorf("ID field %s not found in entity", idFieldName)
	}

	// Get UpdatedAt from EntityAuditMetadata
	auditField := itemValue.FieldByName("EntityAuditMetadata")
	if !auditField.IsValid() {
		return nil, fmt.Errorf("EntityAuditMetadata field not found in entity")
	}

	updatedAtField := auditField.FieldByName("UpdatedAt")
	if !updatedAtField.IsValid() {
		return nil, fmt.Errorf("UpdatedAt field not found in EntityAuditMetadata")
	}

	updatedAt, ok := updatedAtField.Interface().(time.Time)
	if !ok {
		return nil, fmt.Errorf("UpdatedAt field is not time.Time type")
	}

	// Generate cursor
	nextCursor, err := EncodeCursor(idValue, updatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to encode cursor: %w", err)
	}

	return &nextCursor, nil
}

// getStringValue extracts string value from reflect.Value regardless of underlying type
func getStringValue(field reflect.Value) string {
	switch field.Kind() {
	case reflect.String:
		return field.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return fmt.Sprintf("%d", field.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return fmt.Sprintf("%d", field.Uint())
	default:
		// For UUID or other types, convert to string
		return fmt.Sprintf("%v", field.Interface())
	}
}

// toPascalCase converts snake_case to PascalCase
func toPascalCase(s string) string {
	result := ""
	capitalize := true

	for _, char := range s {
		if char == '_' {
			capitalize = true
		} else if capitalize {
			if char >= 'a' && char <= 'z' {
				result += string(char - 32) // Convert to uppercase
			} else {
				result += string(char)
			}
			capitalize = false
		} else {
			result += string(char)
		}
	}

	return result
}
