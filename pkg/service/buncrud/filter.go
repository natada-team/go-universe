package buncrud

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/uptrace/bun"

	"k3mart.tech/public/go-universe/pkg/service/crud"
)

// ApplyFilters applies the filter group to the query
func ApplyFilters(query *bun.SelectQuery, filterGroup *crud.FilterGroup) {
	if filterGroup == nil {
		return
	}

	// Build the WHERE clause for the group
	query.WhereGroup(string(filterGroup.Operator), func(q *bun.SelectQuery) *bun.SelectQuery {
		for _, f := range filterGroup.Filters {
			switch v := f.(type) {
			case crud.Filter:
				applyFilter(q, v)
			case *crud.FilterGroup:
				// Handle pointer to FilterGroup
				ApplyFilters(q, v)
			case crud.FilterGroup:
				// Handle FilterGroup by value
				ApplyFilters(q, &v)
			default:
				// Handle potential marshaling from map[string]interface{}
				if marshaled, err := json.Marshal(f); err == nil {
					var concreteFilter crud.Filter
					if err := json.Unmarshal(marshaled, &concreteFilter); err == nil {
						applyFilter(q, concreteFilter)
						continue
					}

					var concreteGroup crud.FilterGroup
					if err := json.Unmarshal(marshaled, &concreteGroup); err == nil {
						ApplyFilters(q, &concreteGroup)
						continue
					}
				}
			}
		}
		return q
	})
}

// applyFilter applies a single filter to the query
func applyFilter(q *bun.SelectQuery, filter crud.Filter) {
	switch filter.Operator {
	case crud.OperatorEqual:
		q.Where("? = ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorNotEqual:
		q.Where("? != ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorGreaterThan:
		q.Where("? > ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorGreaterThanOrEqual:
		q.Where("? >= ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorLessThan:
		q.Where("? < ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorLessThanOrEqual:
		q.Where("? <= ?", bun.Ident(filter.Field), filter.Value)
	case crud.OperatorLike:
		q.Where("? LIKE ?", bun.Ident(filter.Field), fmt.Sprintf("%%%v%%", filter.Value))
	case crud.OperatorILike:
		q.Where("? ILIKE ?", bun.Ident(filter.Field), fmt.Sprintf("%%%v%%", filter.Value))
	case crud.OperatorIn:
		val := reflect.ValueOf(filter.Value)
		if val.Kind() == reflect.Slice || val.Kind() == reflect.Array {
			if val.Len() > 0 {
				q.Where("? IN (?)", bun.Ident(filter.Field), bun.In(filter.Value))
			}
		}
	case crud.OperatorNotIn:
		val := reflect.ValueOf(filter.Value)
		if val.Kind() == reflect.Slice || val.Kind() == reflect.Array {
			if val.Len() > 0 {
				q.Where("? NOT IN (?)", bun.Ident(filter.Field), bun.In(filter.Value))
			}
		}
	case crud.OperatorIsNull:
		q.Where("? IS NULL", bun.Ident(filter.Field))
	case crud.OperatorIsNotNull:
		q.Where("? IS NOT NULL", bun.Ident(filter.Field))
	case "composite_gt":
		// Handle composite cursor: (id_field, updated_at) > ('x', 'y')
		if compositeValue, ok := filter.Value.(map[string]interface{}); ok {
			if id, hasID := compositeValue["id"]; hasID {
				if updatedAt, hasUpdatedAt := compositeValue["updated_at"]; hasUpdatedAt {
					if idField, hasIDField := compositeValue["id_field"]; hasIDField {
						// Use specified ID field name (e.g., "village_id", "product_id")
						q.Where("(?, ?) > (?, ?)",
							bun.Ident("updated_at"), bun.Ident(idField.(string)),
							updatedAt, id)
					} else {
						// Fallback to generic pattern
						q.Where("(?, ?) > (?, ?)",
							bun.Ident("updated_at"), bun.Ident(filter.Field+"_id"),
							updatedAt, id)
					}
				}
			}
		}
	}
}

type whereBuild struct {
	sql  string
	args []any
}

var identRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

func identExpr(field string) (expr string, args []any, ok bool) {
	f := strings.TrimSpace(field)
	if f == "" {
		return "", nil, false
	}

	parts := strings.Split(f, ".")
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if !identRe.MatchString(p) {
			return "", nil, false
		}
		args = append(args, bun.Ident(p))
	}

	// "? . ? . ?" (SQL tetap valid walau ada spasi di sekitar dot)
	expr = strings.Repeat("? . ", len(parts)-1) + "?"
	return expr, args, true
}

func buildWhereFromGroup(group *crud.FilterGroup) (whereBuild, error) {
	if group == nil || len(group.Filters) == 0 {
		return whereBuild{}, nil
	}

	logOp := strings.ToUpper(strings.TrimSpace(string(group.Operator)))
	if logOp != "OR" {
		logOp = "AND"
	}

	var parts []string
	var args []any

	for _, item := range group.Filters {
		// item bisa Filter / *Filter / FilterGroup / *FilterGroup / map[string]any (hasil json unmarshal)
		switch v := item.(type) {

		case crud.Filter:
			w, err := buildWhereFromFilter(&v)
			if err != nil {
				return whereBuild{}, err
			}
			if w.sql != "" {
				parts = append(parts, w.sql)
				args = append(args, w.args...)
			}

		case *crud.Filter:
			if v == nil {
				continue
			}
			w, err := buildWhereFromFilter(v)
			if err != nil {
				return whereBuild{}, err
			}
			if w.sql != "" {
				parts = append(parts, w.sql)
				args = append(args, w.args...)
			}

		case crud.FilterGroup:
			w, err := buildWhereFromGroup(&v)
			if err != nil {
				return whereBuild{}, err
			}
			if w.sql != "" {
				parts = append(parts, w.sql)
				args = append(args, w.args...)
			}

		case *crud.FilterGroup:
			if v == nil {
				continue
			}
			w, err := buildWhereFromGroup(v)
			if err != nil {
				return whereBuild{}, err
			}
			if w.sql != "" {
				parts = append(parts, w.sql)
				args = append(args, w.args...)
			}

		case map[string]any:
			// deteksi group vs filter dari keys
			if _, ok := v["filters"]; ok {
				g, err := mapToFilterGroup(v)
				if err != nil {
					return whereBuild{}, err
				}
				w, err := buildWhereFromGroup(g)
				if err != nil {
					return whereBuild{}, err
				}
				if w.sql != "" {
					parts = append(parts, w.sql)
					args = append(args, w.args...)
				}
			} else {
				f, err := mapToFilter(v)
				if err != nil {
					return whereBuild{}, err
				}
				w, err := buildWhereFromFilter(f)
				if err != nil {
					return whereBuild{}, err
				}
				if w.sql != "" {
					parts = append(parts, w.sql)
					args = append(args, w.args...)
				}
			}

		default:
			// ignore tipe tak dikenal
			continue
		}
	}

	if len(parts) == 0 {
		return whereBuild{}, nil
	}

	joined := strings.Join(parts, " "+logOp+" ")
	return whereBuild{
		sql:  fmt.Sprintf("( %s )", joined),
		args: args,
	}, nil
}

func buildWhereFromFilter(f *crud.Filter) (whereBuild, error) {
	if f == nil {
		return whereBuild{}, nil
	}

	colExpr, colArgs, ok := identExpr(f.Field)
	if !ok {
		return whereBuild{}, fmt.Errorf("field filter invalid (hanya identifier / dot-identifier): %s", f.Field)
	}

	op := strings.ToLower(strings.TrimSpace(string(f.Operator)))

	switch crud.FilterOperator(op) {

	case crud.OperatorIsNull:
		return whereBuild{
			sql:  fmt.Sprintf("%s IS NULL", colExpr),
			args: colArgs,
		}, nil

	case crud.OperatorIsNotNull:
		return whereBuild{
			sql:  fmt.Sprintf("%s IS NOT NULL", colExpr),
			args: colArgs,
		}, nil

	case crud.OperatorIn, crud.OperatorNotIn:
		// Value harus slice/array

		slice, ok := toSliceAny(f.Value)
		if !ok {
			return whereBuild{}, fmt.Errorf("operator %s butuh array/slice pada field %s", op, f.Field)
		}
		kw := "IN"
		if crud.FilterOperator(op) == crud.OperatorNotIn {
			kw = "NOT IN"
		}
		return whereBuild{
			sql:  fmt.Sprintf("%s %s (?)", colExpr, kw),
			args: append(colArgs, bun.In(slice)),
		}, nil

	case crud.OperatorBetween:
		arr, ok := toSliceAny(f.Value)
		if !ok || len(arr) != 2 {
			return whereBuild{}, fmt.Errorf("operator between butuh array 2 elemen pada field %s", f.Field)
		}

		return whereBuild{
			sql:  fmt.Sprintf("%s BETWEEN ? AND ?", colExpr),
			args: append(colArgs, arr[0], arr[1]),
		}, nil

	case crud.OperatorLike, crud.OperatorILike:
		kw := "LIKE"
		if crud.FilterOperator(op) == crud.OperatorILike {
			kw = "ILIKE" // khusus postgres; kalau DB lain, bisa fallback ke LIKE
		}
		return whereBuild{
			sql:  fmt.Sprintf("%s %s ?", colExpr, kw),
			args: append(colArgs, f.Value),
		}, nil

	case crud.OperatorEqual, crud.OperatorNotEqual, crud.OperatorGreaterThan, crud.OperatorGreaterThanOrEqual, crud.OperatorLessThan, crud.OperatorLessThanOrEqual:
		sqlOp := map[crud.FilterOperator]string{
			crud.OperatorEqual:              "=",
			crud.OperatorNotEqual:           "<>",
			crud.OperatorGreaterThan:        ">",
			crud.OperatorGreaterThanOrEqual: ">=",
			crud.OperatorLessThan:           "<",
			crud.OperatorLessThanOrEqual:    "<=",
		}[crud.FilterOperator(op)]

		return whereBuild{
			sql:  fmt.Sprintf("%s %s ?", colExpr, sqlOp),
			args: append(colArgs, f.Value),
		}, nil

	default:
		return whereBuild{}, fmt.Errorf("operator tidak dikenal: %s", op)
	}
}

// helper: konversi any -> []any
func toSliceAny(v any) ([]any, bool) {
	switch t := v.(type) {
	case []any:
		return t, true
	case []string:
		out := make([]any, len(t))
		for i := range t {
			out[i] = t[i]
		}
		return out, true
	case []int:
		out := make([]any, len(t))
		for i := range t {
			out[i] = t[i]
		}
		return out, true
	case []int64:
		out := make([]any, len(t))
		for i := range t {
			out[i] = t[i]
		}
		return out, true
	default:
		return nil, false
	}
}

// mapToFilter converts a map to a Filter instance
func mapToFilter(m map[string]any) (*crud.Filter, error) {
	field, _ := m["field"].(string)
	op, _ := m["operator"].(string)

	// "value" bisa tipe apa pun
	val, ok := m["value"]
	if !ok {
		val = nil
	}

	if field == "" || op == "" {
		return nil, fmt.Errorf("format filter invalid: %+v", m)
	}

	return &crud.Filter{
		Field:    field,
		Operator: crud.FilterOperator(op),
		Value:    val,
	}, nil
}

func mapToFilterGroup(m map[string]any) (*crud.FilterGroup, error) {
	op, _ := m["operator"].(string)
	rawFilters, ok := m["filters"].([]any)
	if !ok {
		return nil, fmt.Errorf("format filterGroup invalid: %+v", m)
	}
	g := &crud.FilterGroup{
		Operator: crud.LogicalOperator(op),
		Filters:  rawFilters,
	}
	return g, nil
}
