package middleware

import "context"

type contextKey string

const (
	userIDKey   contextKey = "user_id"
	tenantIDKey contextKey = "tenant_id"
	roleKey     contextKey = "role"
)

func GetUserIDFromContext(ctx context.Context) uint {
	if v, ok := ctx.Value(userIDKey).(uint); ok {
		return v
	}
	return 0
}

func GetTenantIDFromContext(ctx context.Context) uint {
	if v, ok := ctx.Value(tenantIDKey).(uint); ok {
		return v
	}
	return 0
}

func GetRoleFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(roleKey).(string); ok {
		return v
	}
	return ""
}
