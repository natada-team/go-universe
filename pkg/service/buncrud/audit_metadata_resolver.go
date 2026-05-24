package buncrud

import (
	"context"

	"github.com/google/uuid"
)

// AuditMetadata represents the user information needed for audit fields
type AuditMetadata struct {
	UserID   uuid.UUID
	UserName string
}

// UserInfoExtractor is a function type that extracts user info from context
type UserInfoExtractor func(ctx context.Context) (UserInfo, bool)

// UserInfo represents user information for audit purposes
type UserInfo struct {
	ID   uuid.UUID
	Name string
}

// AuditMetadataResolver provides audit metadata resolution functionality
type AuditMetadataResolver struct {
	userInfoExtractor UserInfoExtractor
}

// AuditMetadataResolverOpts contains options for creating AuditMetadataResolver
type AuditMetadataResolverOpts struct {
	UserInfoExtractor UserInfoExtractor
}

// contextKey is an unexported type to prevent collisions with context keys from other packages
type contextKey string

const (
	// auditResolverKey is the key used to store and retrieve AuditMetadataResolver from the context
	auditResolverKey = contextKey("audit_resolver")
)

// NewAuditMetadataResolver creates a new AuditMetadataResolver
func NewAuditMetadataResolver(opts AuditMetadataResolverOpts) *AuditMetadataResolver {
	return &AuditMetadataResolver{
		userInfoExtractor: opts.UserInfoExtractor,
	}
}

// GetAuditMetadata extracts audit metadata from the context using the injected extractor
func (r *AuditMetadataResolver) GetAuditMetadata(ctx context.Context) (AuditMetadata, bool) {
	userInfo, ok := r.userInfoExtractor(ctx)
	if !ok {
		return AuditMetadata{}, false
	}

	return AuditMetadata{
		UserID:   userInfo.ID,
		UserName: userInfo.Name,
	}, true
}

// WithAuditMetadataResolver embeds the provided AuditMetadataResolver into the context
func WithAuditMetadataResolver(ctx context.Context, resolver *AuditMetadataResolver) context.Context {
	return context.WithValue(ctx, auditResolverKey, resolver)
}

// GetAuditMetadataResolver extracts the AuditMetadataResolver from the context
func GetAuditMetadataResolver(ctx context.Context) (*AuditMetadataResolver, bool) {
	resolver, ok := ctx.Value(auditResolverKey).(*AuditMetadataResolver)
	return resolver, ok
}
