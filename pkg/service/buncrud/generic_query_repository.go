package buncrud

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"strings"

	"github.com/uptrace/bun"

	"k3mart.tech/public/go-universe/pkg/service/crud"
	"k3mart.tech/public/go-universe/pkg/service/otelsvc"
)

type selectQueryModifier func(ctx context.Context, query *bun.SelectQuery) (*bun.SelectQuery, error)

// GenericQueryRepository defines the common query repository interface
type GenericQueryRepository[T any] interface {
	WithTx(ctx context.Context, tx bun.Tx) GenericQueryRepository[T]
	FindAll(ctx context.Context, options *crud.QueryOptions, relations ...string) (*crud.PageResult[T], error)
	FindAllWithQueryModifier(ctx context.Context, options *crud.QueryOptions, selectQueryModifier selectQueryModifier) (*crud.PageResult[T], error)
	FindIn(ctx context.Context, column string, values []any, options *crud.QueryOptions) ([]*T, error)
	FindByPK(ctx context.Context, entityWithPK *T, relations ...string) (*T, error)
	FindOne(ctx context.Context, options *crud.QueryOptions, relations ...string) (*T, error)
	Exists(ctx context.Context, entityWithPK *T) (bool, error)
	ExistsBy(ctx context.Context, options *crud.QueryOptions, relations ...string) (bool, error)
	QueryBuilder(ctx context.Context, options *crud.QueryOptions, relations ...string) *bun.SelectQuery
	RawQuery(ctx context.Context, baseQuery string, baseArgs []any, options *crud.QueryOptions) (*crud.PageResult[T], error)
}

// BaseQueryRepositoryImpl implements GenericQueryRepository
type BaseQueryRepositoryImpl[T any] struct {
	db bun.IDB
}

// NewBaseQueryRepository creates a new BaseQueryRepository
func NewBaseQueryRepository[T any](db bun.IDB) GenericQueryRepository[T] {
	return &BaseQueryRepositoryImpl[T]{db: db}
}

// WithTx returns a new repository instance that uses the provided transaction.
func (r *BaseQueryRepositoryImpl[T]) WithTx(ctx context.Context, tx bun.Tx) GenericQueryRepository[T] {
	_, span := otelsvc.StartSpan(ctx, "Buncrud/WithTx")
	defer span.End()

	return &BaseQueryRepositoryImpl[T]{
		db: tx,
	}
}

// QueryBuilder creates a new query builder with applied options
func (r *BaseQueryRepositoryImpl[T]) QueryBuilder(ctx context.Context, options *crud.QueryOptions, relations ...string) *bun.SelectQuery {
	_, span := otelsvc.StartSpan(ctx, "Buncrud/QueryBuilder")
	defer span.End()

	var entity T
	query := r.db.NewSelect().Model(&entity)

	// Apply relations
	for _, rel := range relations {
		query.Relation(rel)
	}

	opts := crud.NewQueryOptions()
	if options != nil {
		opts = options
	}

	// Apply filters
	if opts.Filters != nil {
		ApplyFilters(query, opts.Filters)
	}

	// Apply pagination
	if opts.Pagination != nil && opts.Pagination.Page > 0 && opts.Pagination.PageSize > 0 {
		if opts.Pagination.PageSize < 1 {
			opts.Pagination.PageSize = 10
		}
		ApplyPagination(query, opts.Pagination)
	}

	if opts.Sorts != nil {
		for _, s := range opts.Sorts {
			direction := strings.ToUpper(s.Direction)
			if direction != "ASC" && direction != "DESC" {
				direction = "ASC"
			}
			query.Order(fmt.Sprintf("%s %s", s.Field, direction))
		}
	}

	return query
}

// FindAll finds all entities matching the given options, with pagination and with count.
func (r *BaseQueryRepositoryImpl[T]) FindAll(ctx context.Context, options *crud.QueryOptions, relations ...string) (*crud.PageResult[T], error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/FindAll", map[string]any{
		"pagination": options.Pagination,
		"filters":    options.Filters,
		"sorts":      options.Sorts,
		"relations":  relations,
	})
	defer span.End()

	return r.findAllBase(ctx, options, nil, relations...)
}

// FindAll finds all entities matching the given options, with pagination and with count.
func (r *BaseQueryRepositoryImpl[T]) FindAllWithQueryModifier(ctx context.Context, options *crud.QueryOptions, selectQueryModifier selectQueryModifier) (*crud.PageResult[T], error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/FindFindAllWithQueryModifierAll", map[string]any{
		"pagination": options.Pagination,
		"filters":    options.Filters,
		"sorts":      options.Sorts,
	})
	defer span.End()

	return r.findAllBase(ctx, options, selectQueryModifier, nil...)
}

// FindIn finds multiple entities where the given column is in the given values.
func (r *BaseQueryRepositoryImpl[T]) FindIn(ctx context.Context, column string, values []any, options *crud.QueryOptions) ([]*T, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/FindIn", map[string]any{
		"column":  column,
		"values":  values,
		"options": options,
	})
	defer span.End()

	var entities []*T
	query := r.QueryBuilder(ctx, options).Where(fmt.Sprintf("%s IN (?)", column), bun.In(values))

	if err := query.Scan(ctx, &entities); err != nil {
		return nil, err
	}

	return entities, nil
}

// FindByPK finds an entity by ID with optional relations.
// It returns ErrNotFound if the entity is not found.
func (r *BaseQueryRepositoryImpl[T]) FindByPK(ctx context.Context, entityWithPK *T, relations ...string) (*T, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/FindByPK", map[string]any{
		"entityWithPK": entityWithPK,
		"relations":    relations,
	})
	defer span.End()

	query := r.db.NewSelect().Model(entityWithPK).WherePK()

	for _, relation := range relations {
		query.Relation(relation)
	}

	if err := query.Scan(ctx); err != nil {
		if err == sql.ErrNoRows {
			return nil, crud.ErrNotFound
		}
		return nil, err
	}

	return entityWithPK, nil
}

// FindOne finds a single entity matching the given filters.
func (r *BaseQueryRepositoryImpl[T]) FindOne(ctx context.Context, options *crud.QueryOptions, relations ...string) (*T, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/FindOne", map[string]any{
		"options":   options,
		"relations": relations,
	})
	defer span.End()

	var entity T

	query := r.QueryBuilder(ctx, options, relations...).Limit(1)

	if err := query.Scan(ctx, &entity); err != nil {
		if err == sql.ErrNoRows {
			return nil, crud.ErrNotFound
		}
		return nil, err
	}

	return &entity, nil
}

// Exists checks if an entity with the given ID exists
func (r *BaseQueryRepositoryImpl[T]) Exists(ctx context.Context, entityWithPK *T) (bool, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/Exists", map[string]any{
		"entityWithPK": entityWithPK,
	})
	defer span.End()

	exists, err := r.db.NewSelect().Model(entityWithPK).
		WherePK().
		Exists(ctx)
	return exists, err
}

// ExistsBy checks if an entity with the given ID exists
func (r *BaseQueryRepositoryImpl[T]) ExistsBy(ctx context.Context, options *crud.QueryOptions, relations ...string) (bool, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/ExistsBy", map[string]any{
		"options":   options,
		"relations": relations,
	})
	defer span.End()

	query := r.QueryBuilder(ctx, options, relations...).Limit(1)

	exists, err := query.Exists(ctx)
	return exists, err
}

// findAllBase finds all entities matching the given options, with pagination and with count.
func (r *BaseQueryRepositoryImpl[T]) findAllBase(ctx context.Context, options *crud.QueryOptions, selectQueryModifier selectQueryModifier, relations ...string) (*crud.PageResult[T], error) {
	var entities []T
	var count int
	var err error

	defaultPagination := &crud.Pagination{
		Page:     1,
		PageSize: 10,
	}

	if options == nil {
		options = &crud.QueryOptions{
			Pagination: defaultPagination,
		}
	} else if options.Pagination == nil {
		options.Pagination = defaultPagination
	}

	// Build the base query
	query := r.QueryBuilder(ctx, options, relations...)

	if selectQueryModifier != nil {
		query, err = selectQueryModifier(ctx, query)
		if err != nil {
			return nil, fmt.Errorf("Error in select query modifier: %w", err)
		}
	}

	// Get the total count of items if requested
	if options != nil && options.Pagination != nil && options.Pagination.WithCount {
		count, err = query.Count(ctx)
		if err != nil {
			return nil, err
		}
	}

	// Execute the query
	if err := query.Scan(ctx, &entities); err != nil {
		return nil, err
	}

	// Create the page result
	pageResult := &crud.PageResult[T]{
		Items: entities,
	}

	if options != nil && options.Pagination != nil {
		pageResult.Pagination.Page = options.Pagination.Page
		pageResult.Pagination.PageSize = options.Pagination.PageSize

		if options.Pagination.WithCount {
			pageResult.Pagination.TotalRows = count
			if options.Pagination.PageSize > 0 {
				pageResult.Pagination.TotalPages = int(math.Ceil(float64(count) / float64(options.Pagination.PageSize)))
			}
			pageResult.Pagination.HasNext = pageResult.Pagination.Page*pageResult.Pagination.PageSize < int(pageResult.Pagination.TotalRows)
		}
	}

	return pageResult, nil
}

func (r *BaseQueryRepositoryImpl[T]) RawQuery(ctx context.Context, baseQuery string, baseArgs []any, options *crud.QueryOptions) (*crud.PageResult[T], error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/RawQuery", map[string]any{
		"query":   baseQuery,
		"options": options,
	})
	defer span.End()

	var entities []T

	page := 1
	pageSize := 10
	withCount := false
	withDeleted := true

	if options != nil && options.Pagination != nil {
		if options.Pagination.Page > 0 {
			page = options.Pagination.Page
		}
		if options.Pagination.PageSize > 0 {
			pageSize = options.Pagination.PageSize
		}
		withCount = options.Pagination.WithCount
		withDeleted = options.Pagination.WithDeleted
	}

	offset := (page - 1) * pageSize

	// filters
	var w whereBuild
	var err error
	if options != nil {
		w, err = buildWhereFromGroup(options.Filters)
		if err != nil {
			return nil, err
		}
	}

	// soft delete
	if !withDeleted {
		soft := whereBuild{
			sql:  fmt.Sprintf("%s = ?", "is_deleted"),
			args: []any{false},
		}

		if w.sql == "" {
			w = soft
		} else {
			w = whereBuild{
				sql:  fmt.Sprintf("( %s AND %s )", w.sql, soft.sql),
				args: append(w.args, soft.args...),
			}
		}
	}

	whereSQL := ""
	whereArgs := []any{}
	if w.sql != "" {
		whereSQL = " WHERE " + w.sql
		whereArgs = w.args
	}

	// sorting
	ob := orderBuild{}
	if options != nil {
		ob, err = buildOrderBy(options.Sorts)
		if err != nil {
			return nil, err
		}
	}

	// DATA QUERY
	dataQuery := fmt.Sprintf(
		"SELECT * FROM ( %s ) AS q%s%s LIMIT ? OFFSET ?",
		baseQuery, whereSQL, ob.sql,
	)

	dataArgs := make([]any, 0, len(baseArgs)+len(whereArgs)+len(ob.args)+2)
	dataArgs = append(dataArgs, baseArgs...)
	dataArgs = append(dataArgs, whereArgs...)
	dataArgs = append(dataArgs, ob.args...)
	dataArgs = append(dataArgs, pageSize, offset)

	if err := r.db.NewRaw(dataQuery, dataArgs...).Scan(ctx, &entities); err != nil {
		return nil, err
	}

	pageResult := &crud.PageResult[T]{
		Items: entities,
		Pagination: crud.PaginationResult{
			Page:       page,
			PageSize:   pageSize,
			TotalPages: 0,
			TotalRows:  0,
		},
	}

	// COUNT (optional)
	if withCount {
		countQuery := fmt.Sprintf("SELECT COUNT(1) FROM ( %s ) AS q%s", baseQuery, whereSQL)

		var total int
		countArgs := make([]any, 0, len(baseArgs)+len(whereArgs))
		countArgs = append(countArgs, baseArgs...)
		countArgs = append(countArgs, whereArgs...)

		if err := r.db.NewRaw(countQuery, countArgs...).Scan(ctx, &total); err != nil {
			return nil, err
		}

		pageResult.Pagination.TotalRows = total
		if pageSize > 0 {
			pageResult.Pagination.TotalPages = total / pageSize
			if total%pageSize != 0 {
				pageResult.Pagination.TotalPages++
			}
		}
	}

	return pageResult, nil
}
