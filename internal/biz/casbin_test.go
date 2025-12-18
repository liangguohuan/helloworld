package biz

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
)

func TestCasbinUsecase_Enforce_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	// Add a policy
	ctx := context.Background()
	sub := "user1"
	obj := "data1"
	act := "read"

	_, err := repo.AddPolicy(ctx, sub, obj, act)
	if err != nil {
		t.Fatalf("Failed to add policy: %v", err)
	}

	// Test enforcement
	allowed, err := uc.Enforce(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if !allowed {
		t.Error("Expected allowed, got denied")
	}
}

func TestCasbinUsecase_Enforce_Denied(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	// Add a different policy
	ctx := context.Background()
	sub := "user1"
	obj := "data1"
	act := "read"

	_, err := repo.AddPolicy(ctx, sub, obj, "write") // Only write permission
	if err != nil {
		t.Fatalf("Failed to add policy: %v", err)
	}

	// Test enforcement for read (should be denied)
	allowed, err := uc.Enforce(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if allowed {
		t.Error("Expected denied, got allowed")
	}
}

func TestCasbinUsecase_Enforce_RoleBased(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()

	// Add role-based policy
	role := "admin"
	obj := "data1"
	act := "read"

	// Add policy for role
	_, err := repo.AddPolicy(ctx, role, obj, act)
	if err != nil {
		t.Fatalf("Failed to add policy for role: %v", err)
	}

	// Assign role to user
	user := "user1"
	_, err = repo.AddRoleForUser(ctx, user, role)
	if err != nil {
		t.Fatalf("Failed to add role for user: %v", err)
	}

	// Test enforcement - user should have permission via role
	allowed, err := uc.Enforce(ctx, user, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if !allowed {
		t.Error("Expected allowed via role, got denied")
	}
}

func TestCasbinUsecase_AddPolicy_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()
	sub := "user1"
	obj := "data1"
	act := "read"

	// Add policy
	success, err := uc.AddPolicy(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("AddPolicy failed: %v", err)
	}
	if !success {
		t.Error("Expected AddPolicy to return true")
	}

	// Verify policy was added
	allowed, err := uc.Enforce(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if !allowed {
		t.Error("Policy was not added correctly")
	}
}

func TestCasbinUsecase_DeletePolicy_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()
	sub := "user1"
	obj := "data1"
	act := "read"

	// Add policy first
	_, err := repo.AddPolicy(ctx, sub, obj, act)
	if err != nil {
		t.Fatalf("Failed to add policy: %v", err)
	}

	// Verify policy exists
	allowed, err := uc.Enforce(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if !allowed {
		t.Fatal("Policy should exist before removal")
	}

	// Delete policy
	success, err := uc.DeletePolicy(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("DeletePolicy failed: %v", err)
	}
	if !success {
		t.Error("Expected DeletePolicy to return true")
	}

	// Verify policy was removed
	allowed, err = uc.Enforce(ctx, sub, obj, act)
	if err != nil {
		t.Errorf("Enforce failed: %v", err)
	}
	if allowed {
		t.Error("Policy was not removed correctly")
	}
}

func TestCasbinUsecase_AddRoleForUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()
	user := "user1"
	role := "admin"

	// Add role for user
	success, err := uc.AddRoleForUser(ctx, user, role)
	if err != nil {
		t.Errorf("AddRoleForUser failed: %v", err)
	}
	if !success {
		t.Error("Expected AddRoleForUser to return true")
	}

	// Verify role was added
	roles, err := uc.GetRolesForUser(ctx, user)
	if err != nil {
		t.Errorf("GetRolesForUser failed: %v", err)
	}
	if len(roles) != 1 || roles[0] != role {
		t.Errorf("Expected role %s, got %v", role, roles)
	}
}

func TestCasbinUsecase_DeleteRoleForUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()
	user := "user1"
	role := "admin"

	// Add role first
	_, err := repo.AddRoleForUser(ctx, user, role)
	if err != nil {
		t.Fatalf("Failed to add role: %v", err)
	}

	// Verify role exists
	roles, err := uc.GetRolesForUser(ctx, user)
	if err != nil {
		t.Errorf("GetRolesForUser failed: %v", err)
	}
	if len(roles) != 1 || roles[0] != role {
		t.Fatal("Role should exist before removal")
	}

	// Delete role
	success, err := uc.DeleteRoleForUser(ctx, user, role)
	if err != nil {
		t.Errorf("DeleteRoleForUser failed: %v", err)
	}
	if !success {
		t.Error("Expected DeleteRoleForUser to return true")
	}

	// Verify role was deleted
	roles, err = uc.GetRolesForUser(ctx, user)
	if err != nil {
		t.Errorf("GetRolesForUser failed: %v", err)
	}
	if len(roles) != 0 {
		t.Errorf("Expected no roles, got %v", roles)
	}
}

func TestCasbinUsecase_GetRolesForUser_Success(t *testing.T) {
	// Setup
	repo := NewFakeCasbinRepo()
	logger := log.NewStdLogger(nil)
	uc := NewCasbinUsecase(repo, logger)

	ctx := context.Background()
	user := "user1"
	rolesToAdd := []string{"admin", "editor", "viewer"}

	// Add multiple roles
	for _, role := range rolesToAdd {
		_, err := repo.AddRoleForUser(ctx, user, role)
		if err != nil {
			t.Fatalf("Failed to add role %s: %v", role, err)
		}
	}

	// Get roles
	roles, err := uc.GetRolesForUser(ctx, user)
	if err != nil {
		t.Errorf("GetRolesForUser failed: %v", err)
	}

	// Verify all roles are present
	if len(roles) != len(rolesToAdd) {
		t.Errorf("Expected %d roles, got %d", len(rolesToAdd), len(roles))
	}

	// Check each role (order doesn't matter)
	roleMap := make(map[string]bool)
	for _, role := range roles {
		roleMap[role] = true
	}

	for _, expectedRole := range rolesToAdd {
		if !roleMap[expectedRole] {
			t.Errorf("Missing role: %s", expectedRole)
		}
	}
}
