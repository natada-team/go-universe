package buncrud

import (
	"fmt"
	"strings"

	"k3mart.tech/public/go-universe/pkg/service/crud"
)

type orderBuild struct {
	sql  string
	args []any
}

func normalizeSortDir(dir string) string {
	d := strings.ToUpper(strings.TrimSpace(dir))
	if d == "DESC" {
		return "DESC"
	}
	return "ASC"
}

func buildOrderBy(sorts []*crud.Sort) (orderBuild, error) {
	if len(sorts) == 0 {
		return orderBuild{}, nil
	}

	var parts []string
	var args []any

	for _, s := range sorts {
		if s == nil {
			continue
		}
		colExpr, colArgs, ok := identExpr(s.Field)
		if !ok {
			return orderBuild{}, fmt.Errorf("field sort invalid (hanya identifier / dot-identifier): %s", s.Field)
		}
		dir := normalizeSortDir(s.Direction)

		// ORDER BY <identExpr> ASC/DESC
		parts = append(parts, fmt.Sprintf("%s %s", colExpr, dir))
		args = append(args, colArgs...)
	}

	if len(parts) == 0 {
		return orderBuild{}, nil
	}

	return orderBuild{
		sql:  " ORDER BY " + strings.Join(parts, ", "),
		args: args,
	}, nil
}
