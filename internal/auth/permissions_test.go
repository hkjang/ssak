package auth

import (
	"context"
	"testing"
)

func TestAPIKeyPermissionsOverrideAdminRole(t *testing.T) {
	ctx := context.WithValue(context.Background(), userKey, User{Role: "platform_admin"})
	ctx = context.WithValue(ctx, apiKeyAuthKey, true)
	ctx = context.WithValue(ctx, permissionKey, []string{"workflow:read"})
	if !HasPermission(ctx, "workflow:read") {
		t.Fatal("granted API key permission was denied")
	}
	if HasPermission(ctx, "settings:manage") {
		t.Fatal("admin API key must not exceed its key permissions")
	}
}

func TestCookieRolePermissions(t *testing.T) {
	ctx := context.WithValue(context.Background(), userKey, User{Role: "viewer"})
	if !HasPermission(ctx, "workflow:read") {
		t.Fatal("viewer should read workflows")
	}
	if HasPermission(ctx, "workflow:write") {
		t.Fatal("viewer should not write workflows")
	}
}
