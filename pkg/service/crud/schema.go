package crud

import (
	"reflect"
	"strings"
)

// GetSortableFields inspects a struct and returns a list of field names that are marked as sortable.
// It uses reflection to read the `sortable:"true"` tag from the struct fields.
// It returns the database column name, which is read from the `bun` tag.
func GetSortableFields(entity interface{}) []string {
	var sortableFields []string
	val := reflect.TypeOf(entity)

	// If the type is a pointer, get the underlying element
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)

		// Recursively get sortable fields from embedded structs
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			anonymousStruct := reflect.New(field.Type).Interface()
			sortableFields = append(sortableFields, GetSortableFields(anonymousStruct)...)
			continue
		}

		if tag, ok := field.Tag.Lookup("sortable"); ok && tag == "true" {
			// Extract the column name from the bun tag (e.g., "store_review_template_title")
			bunTag := field.Tag.Get("bun")
			columnName := strings.Split(bunTag, ",")[0]
			if columnName != "" && columnName != "-" {
				sortableFields = append(sortableFields, columnName)
			}
		}
	}

	return sortableFields
}
