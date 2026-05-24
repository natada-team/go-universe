package buncrud

import (
	"context"
	"reflect"
	"time"

	"github.com/google/uuid"
)

func SetAuditFieldsForCreate(ctx context.Context, model interface{}) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	// We expect a struct.
	if v.Kind() != reflect.Struct {
		return
	}

	field := v.FieldByName("EntityAuditMetadata")
	if !field.IsValid() || !field.CanSet() {
		return
	}

	// Set timestamp fields directly using reflection to ensure they are modified
	if field.Kind() == reflect.Struct {
		// Direct field access for timestamps
		createdAtField := field.FieldByName("CreatedAt")
		updatedAtField := field.FieldByName("UpdatedAt")
		versionField := field.FieldByName("Version")

		if createdAtField.IsValid() && createdAtField.CanSet() {
			createdAtField.Set(reflect.ValueOf(time.Now()))
		}

		if updatedAtField.IsValid() && updatedAtField.CanSet() {
			updatedAtField.Set(reflect.ValueOf(time.Now()))
		}

		// Set initial version
		if versionField.IsValid() && versionField.CanSet() {
			versionField.Set(reflect.ValueOf(uuid.New()))
		}

		// Set user information if available
		if resolver, ok := GetAuditMetadataResolver(ctx); ok {
			if auditMetadata, ok := resolver.GetAuditMetadata(ctx); ok {
				createdByUserIDField := field.FieldByName("CreatedByUserID")
				createdByUserNameField := field.FieldByName("CreatedByUserName")
				updatedByUserIDField := field.FieldByName("UpdatedByUserID")
				updatedByUserNameField := field.FieldByName("UpdatedByUserName")

				if createdByUserIDField.IsValid() && createdByUserIDField.CanSet() {
					createdByUserIDField.Set(reflect.ValueOf(auditMetadata.UserID))
				}

				if createdByUserNameField.IsValid() && createdByUserNameField.CanSet() {
					createdByUserNameField.Set(reflect.ValueOf(auditMetadata.UserName))
				}

				if updatedByUserIDField.IsValid() && updatedByUserIDField.CanSet() {
					updatedByUserIDField.Set(reflect.ValueOf(auditMetadata.UserID))
				}

				if updatedByUserNameField.IsValid() && updatedByUserNameField.CanSet() {
					updatedByUserNameField.Set(reflect.ValueOf(auditMetadata.UserName))
				}
			}
		}
	}
}

func SetAuditFieldsForUpdate(ctx context.Context, model interface{}) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return
	}

	field := v.FieldByName("EntityAuditMetadata")
	if !field.IsValid() || !field.CanSet() {
		return
	}

	// Set timestamp fields directly using reflection to ensure they are modified
	if field.Kind() == reflect.Struct {
		// Always set UpdatedAt on every update
		updatedAtField := field.FieldByName("UpdatedAt")
		versionField := field.FieldByName("Version")
		if updatedAtField.IsValid() && updatedAtField.CanSet() {
			updatedAtField.Set(reflect.ValueOf(time.Now()))
		}

		// Increment version on every update for optimistic locking
		if versionField.IsValid() && versionField.CanSet() {
			versionField.Set(reflect.ValueOf(uuid.New()))
		}

		// Set user-related fields only if user info is available
		if resolver, ok := GetAuditMetadataResolver(ctx); ok {
			if auditMetadata, ok := resolver.GetAuditMetadata(ctx); ok {
				updatedByUserIDField := field.FieldByName("UpdatedByUserID")
				updatedByUserNameField := field.FieldByName("UpdatedByUserName")

				if updatedByUserIDField.IsValid() && updatedByUserIDField.CanSet() {
					updatedByUserIDField.Set(reflect.ValueOf(auditMetadata.UserID))
				}

				if updatedByUserNameField.IsValid() && updatedByUserNameField.CanSet() {
					updatedByUserNameField.Set(reflect.ValueOf(auditMetadata.UserName))
				}
			}
		}
	}
}

func SetAuditFieldsForDelete(ctx context.Context, model interface{}) {
	v := reflect.ValueOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return
	}

	field := v.FieldByName("EntityAuditMetadata")
	if !field.IsValid() || !field.CanSet() {
		return
	}

	// Set fields directly using reflection to ensure they are modified
	if field.Kind() == reflect.Struct {
		versionField := field.FieldByName("Version")
		if versionField.IsValid() && versionField.CanSet() {
			versionField.Set(reflect.ValueOf(uuid.New()))
		}

		isDeletedField := field.FieldByName("IsDeleted")
		if isDeletedField.IsValid() && isDeletedField.CanSet() {
			isDeletedField.Set(reflect.ValueOf(true))
		}

		// bun's soft delete hook handles setting the DeletedAt timestamp automatically.
		// We only need to set the user who performed the action.
		if resolver, ok := GetAuditMetadataResolver(ctx); ok {
			if auditMetadata, ok := resolver.GetAuditMetadata(ctx); ok {
				deletedByUserIDField := field.FieldByName("DeletedByUserID")
				deletedByUserNameField := field.FieldByName("DeletedByUserName")

				if deletedByUserIDField.IsValid() && deletedByUserIDField.CanSet() {
					deletedByUserIDField.Set(reflect.ValueOf(auditMetadata.UserID))
				}

				if deletedByUserNameField.IsValid() && deletedByUserNameField.CanSet() {
					deletedByUserNameField.Set(reflect.ValueOf(auditMetadata.UserName))
				}
			}
		}
	}
}
