package buncrud

import (
	"context"
	"fmt"
	"reflect"

	"github.com/uptrace/bun"

	"k3mart.tech/public/go-universe/pkg/service/crud"
	"k3mart.tech/public/go-universe/pkg/service/otelsvc"
)

type Condition struct {
	Column string
	Value  any // bisa scalar atau []any
}

// GenericMutationRepository defines the common mutation repository interface
type GenericMutationRepository[T any] interface {
	WithTx(ctx context.Context, tx bun.IDB) GenericMutationRepository[T]
	Create(ctx context.Context, entity *T) (*T, error)
	CreateBulk(ctx context.Context, entities []*T) ([]*T, error)
	Update(ctx context.Context, entity *T) (*T, error)
	UpdateAll(ctx context.Context, entity *T) (*T, error)
	UpdateIn(ctx context.Context, column string, whereValues []any, updateValue *T) (int64, error)
	UpdateWithConditions(ctx context.Context, conds []Condition, updateValue *T) (int64, error)
	Delete(ctx context.Context, entityWithPK *T) error
	DeleteIn(ctx context.Context, column string, values []any) (int64, error)
	DeleteWithConditions(ctx context.Context, conds []Condition) (int64, error)
	HardDelete(ctx context.Context, entityWithPK *T) (int64, error)
	HardDeleteWithConditions(ctx context.Context, conds []Condition) (int64, error)
	QueryRaw(ctx context.Context, query string, params ...any) (int64, error)
}

// BaseMutationRepositoryImpl implements GenericMutationRepository
type BaseMutationRepositoryImpl[T any] struct {
	db bun.IDB
}

// NewBaseMutationRepository creates a new BaseMutationRepository
func NewBaseMutationRepository[T any](db bun.IDB) GenericMutationRepository[T] {
	return &BaseMutationRepositoryImpl[T]{db: db}
}

// WithTx returns a new repository instance that uses the provided transaction.
func (r *BaseMutationRepositoryImpl[T]) WithTx(ctx context.Context, tx bun.IDB) GenericMutationRepository[T] {
	_, span := otelsvc.StartSpan(ctx, "Buncrud/WithTx")
	defer span.End()

	return &BaseMutationRepositoryImpl[T]{
		db: tx,
	}
}

// Create creates a new entity and returns it.
func (r *BaseMutationRepositoryImpl[T]) Create(ctx context.Context, entity *T) (*T, error) {
	ctx, span := otelsvc.StartSpan(ctx, "Buncrud/Create")
	defer span.End()

	_, err := r.db.NewInsert().Model(entity).Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}
	return entity, nil
}

// CreateBulk creates multiple entities in a single query.
func (r *BaseMutationRepositoryImpl[T]) CreateBulk(ctx context.Context, entities []*T) ([]*T, error) {
	ctx, span := otelsvc.StartSpan(ctx, "Buncrud/CreateBulk")
	defer span.End()

	if len(entities) == 0 {
		return entities, nil
	}
	_, err := r.db.NewInsert().Model(&entities).Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}
	return entities, nil
}

// Update updates an existing entity and returns it.
// It returns ErrNotFound if the entity does not exist.
func (r *BaseMutationRepositoryImpl[T]) Update(ctx context.Context, entity *T) (*T, error) {
	ctx, span := otelsvc.StartSpan(ctx, "Buncrud/Update")
	defer span.End()

	res, err := r.db.NewUpdate().Model(entity).WherePK().OmitZero().Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, crud.ErrNotFound
	}

	return entity, nil
}

func (r *BaseMutationRepositoryImpl[T]) UpdateAll(ctx context.Context, entity *T) (*T, error) {
	ctx, span := otelsvc.StartSpan(ctx, "Buncrud/UpdateAll")
	defer span.End()

	res, err := r.db.NewUpdate().Model(entity).WherePK().Returning("*").Exec(ctx)
	if err != nil {
		return nil, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}

	if rowsAffected == 0 {
		return nil, crud.ErrNotFound
	}

	return entity, nil
}

// Update updates an existing entity and returns it.
// It returns ErrNotFound if the entity does not exist.
func (r *BaseMutationRepositoryImpl[T]) UpdateIn(ctx context.Context, column string, whereValues []any, updateValue *T) (int64, error) {
	ctx, span := otelsvc.StartSpan(ctx, "Buncrud/UpdateIn")
	defer span.End()

	res, err := r.db.NewUpdate().Model(updateValue).
		OmitZero().
		Where(fmt.Sprintf("%s IN (?)", column), bun.In(whereValues)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// UpdateWithConditions updates an existing entity with the given conditions.
// It returns ErrNotFound if no entities are found matching the conditions.
// The conditions are AND-ed together.
// If the condition value is a slice, it will be treated as an IN clause.
// If the condition value is not a slice, it will be treated as an '=' clause.
func (r *BaseMutationRepositoryImpl[T]) UpdateWithConditions(ctx context.Context, conds []Condition, updateValue *T) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/UpdateWithConditions", map[string]any{
		"updateValue": updateValue,
		"conditions":  conds,
	})
	defer span.End()

	query := r.db.NewUpdate().Model(updateValue).OmitZero()

	for _, cond := range conds {
		switch v := cond.Value.(type) {
		case []any:
			query = query.Where("? IN (?)", bun.Ident(cond.Column), bun.In(v))
		default:
			query = query.Where("? = ?", bun.Ident(cond.Column), v)
		}
	}

	res, err := query.Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// Delete performs a soft delete on an entity.
// It returns ErrNotFound if the entity does not exist.
func (r *BaseMutationRepositoryImpl[T]) Delete(ctx context.Context, entityWithPK *T) error {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/Delete", map[string]any{
		"entityWithPK": entityWithPK,
	})
	defer span.End()

	q := r.db.NewUpdate().Model(entityWithPK)

	// Check if entityWithPK has UniqueKey field with a value
	v := reflect.ValueOf(entityWithPK)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() == reflect.Struct {
		uniqueKeyField := v.FieldByName("UniqueKey")
		if uniqueKeyField.IsValid() && !uniqueKeyField.IsZero() {
			q = q.Set("unique_key = ?", uniqueKeyField.Interface())
		}

		uniqueKeyField2 := v.FieldByName("UniqueKey2")
		if uniqueKeyField2.IsValid() && !uniqueKeyField2.IsZero() {
			q = q.Set("unique_key2 = ?", uniqueKeyField2.Interface())
		}

		uniqueKeyField3 := v.FieldByName("UniqueKey3")
		if uniqueKeyField3.IsValid() && !uniqueKeyField3.IsZero() {
			q = q.Set("unique_key3 = ?", uniqueKeyField3.Interface())
		}
	}

	res, err := q.
		Set("updated_at = NOW()").
		Set("deleted_at = NOW()").
		Set("is_deleted = TRUE").
		WherePK().
		Exec(ctx)
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return crud.ErrNotFound
	}

	return nil
}

// DeleteIn performs a soft delete on entities.
// It returns ErrNotFound if the affected rows is 0.
func (r *BaseMutationRepositoryImpl[T]) DeleteIn(ctx context.Context, column string, values []any) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/DeleteIn", map[string]any{
		"column": column,
		"values": values,
	})
	defer span.End()

	var entity T

	res, err := r.db.NewUpdate().Model(&entity).
		Set("updated_at = NOW()").
		Set("deleted_at = NOW()").
		Set("is_deleted = TRUE").
		Where(fmt.Sprintf("%s IN (?)", column), bun.In(values)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// DeleteWithConditions performs a soft delete on entities that match the given conditions.
// It returns ErrNotFound if no entities are found matching the conditions.
// The conditions are AND-ed together.
// If the condition value is a slice, it will be treated as an IN clause.
// If the condition value is not a slice, it will be treated as an '=' clause.
func (r *BaseMutationRepositoryImpl[T]) DeleteWithConditions(ctx context.Context, conds []Condition) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/DeleteWithConditions", map[string]any{
		"conditions": conds,
	})
	defer span.End()

	var entity T
	query := r.db.NewDelete().Model(&entity)

	for _, cond := range conds {
		switch v := cond.Value.(type) {
		case []any:
			query = query.Where("? IN (?)", bun.Ident(cond.Column), bun.In(v))
		default:
			query = query.Where("? = ?", bun.Ident(cond.Column), v)
		}
	}

	res, err := query.Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// HardDelete deletes an entity by ID.
// It returns ErrNotFound if the entity does not exist.
func (r *BaseMutationRepositoryImpl[T]) HardDelete(ctx context.Context, entityWithPK *T) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/HardDelete", map[string]any{
		"entityWithPK": entityWithPK,
	})
	defer span.End()

	res, err := r.db.NewDelete().Model(entityWithPK).WherePK().ForceDelete().Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// HardDeleteWithConditions deletes an entity by the given conditions.
// It returns ErrNotFound if no entities are found matching the conditions.
// The conditions are AND-ed together.
// If the condition value is a slice, it will be treated as an IN clause.
// If the condition value is not a slice, it will be treated as an '=' clause.
func (r *BaseMutationRepositoryImpl[T]) HardDeleteWithConditions(ctx context.Context, conds []Condition) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/HardDeleteWithConditions", map[string]any{
		"conditions": conds,
	})
	defer span.End()

	var entity T
	query := r.db.NewDelete().Model(&entity).ForceDelete()

	for _, cond := range conds {
		switch v := cond.Value.(type) {
		case []any:
			query = query.Where("? IN (?)", bun.Ident(cond.Column), bun.In(v))
		default:
			query = query.Where("? = ?", bun.Ident(cond.Column), v)
		}
	}

	res, err := query.Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}

// QueryRaw executes a raw SQL query with given parameters.
// It returns the number of affected rows and an error if any occurs.
func (r *BaseMutationRepositoryImpl[T]) QueryRaw(ctx context.Context, query string, params ...any) (int64, error) {
	ctx, span := otelsvc.StartSpanWithAttributes(ctx, "Buncrud/QueryRaw", map[string]any{
		"query":  query,
		"params": params,
	})
	defer span.End()

	res, err := r.db.NewRaw(query, params...).Exec(ctx)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}

	return rowsAffected, nil
}
