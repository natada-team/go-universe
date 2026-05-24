package crud

// QopLowLevelFilterDefinition defines the low-level filtering capabilities for a single field.
// This is the source of truth for what the database can efficiently filter on.
type QopLowLevelFilterDefinition struct {
	Field             string // The database column name
	AllowAllOperators bool   // If true, all operators are allowed for this field
	AllowedOperators  []FilterOperator // A specific list of allowed operators (if AllowAllOperators is false)
}

// QopLowLevelDefinition defines the interface for a low-level definition of
// filterable and sortable fields for a database entity.
type QopLowLevelDefinition interface {
	GetFilterableFields() []QopLowLevelFilterDefinition
	GetSortableFields() []string
}
