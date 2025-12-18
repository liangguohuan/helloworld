package biz

import (
	"context"

	"github.com/casbin/casbin/v2"
)

// FakeCasbinRepo is a fake implementation of CasbinRepo for testing
type FakeCasbinRepo struct {
	policies map[string]map[string]map[string]bool // sub -> obj -> act -> allowed
	roles    map[string]map[string]bool            // user -> role -> hasRole
}

func NewFakeCasbinRepo() *FakeCasbinRepo {
	return &FakeCasbinRepo{
		policies: make(map[string]map[string]map[string]bool),
		roles:    make(map[string]map[string]bool),
	}
}

func (f *FakeCasbinRepo) Enforce(ctx context.Context, sub, obj, act string) (bool, error) {
	if objMap, ok := f.policies[sub]; ok {
		if actMap, ok := objMap[obj]; ok {
			if allowed, ok := actMap[act]; ok {
				return allowed, nil
			}
		}
	}

	// Check role-based permissions
	if roles, ok := f.roles[sub]; ok {
		for role := range roles {
			if objMap, ok := f.policies[role]; ok {
				if actMap, ok := objMap[obj]; ok {
					if allowed, ok := actMap[act]; ok {
						return allowed, nil
					}
				}
			}
		}
	}

	return false, nil
}

func (f *FakeCasbinRepo) AddPolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	if f.policies[sub] == nil {
		f.policies[sub] = make(map[string]map[string]bool)
	}
	if f.policies[sub][obj] == nil {
		f.policies[sub][obj] = make(map[string]bool)
	}
	f.policies[sub][obj][act] = true
	return true, nil
}

func (f *FakeCasbinRepo) DeletePolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	if f.policies[sub] != nil && f.policies[sub][obj] != nil {
		delete(f.policies[sub][obj], act)
		// Clean up empty maps
		if len(f.policies[sub][obj]) == 0 {
			delete(f.policies[sub], obj)
		}
		if len(f.policies[sub]) == 0 {
			delete(f.policies, sub)
		}
	}
	return true, nil
}

func (f *FakeCasbinRepo) AddRoleForUser(ctx context.Context, user, role string) (bool, error) {
	if f.roles[user] == nil {
		f.roles[user] = make(map[string]bool)
	}
	f.roles[user][role] = true
	return true, nil
}

func (f *FakeCasbinRepo) DeleteRoleForUser(ctx context.Context, user, role string) (bool, error) {
	if f.roles[user] != nil {
		delete(f.roles[user], role)
		if len(f.roles[user]) == 0 {
			delete(f.roles, user)
		}
	}
	return true, nil
}

func (f *FakeCasbinRepo) GetRolesForUser(ctx context.Context, user string) ([]string, error) {
	roles := make([]string, 0, len(f.roles[user]))
	for role := range f.roles[user] {
		roles = append(roles, role)
	}
	return roles, nil
}

func (f *FakeCasbinRepo) GetRolesForUsers(ctx context.Context, users []string) (map[string][]string, error) {
	result := make(map[string][]string)
	for _, user := range users {
		if userRoles, ok := f.roles[user]; ok {
			roles := make([]string, 0, len(userRoles))
			for role := range userRoles {
				roles = append(roles, role)
			}
			result[user] = roles
		} else {
			result[user] = []string{}
		}
	}
	return result, nil
}

func (f *FakeCasbinRepo) GetPolicy(ctx context.Context) ([][]string, error) {
	var policies [][]string
	for sub, objMap := range f.policies {
		for obj, actMap := range objMap {
			for act := range actMap {
				policies = append(policies, []string{sub, obj, act})
			}
		}
	}
	return policies, nil
}

func (f *FakeCasbinRepo) GetFilteredPolicy(ctx context.Context, page, pageSize int32, search string) ([][]string, int32, error) {
	allPolicies, err := f.GetPolicy(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Filter by search (simple substring match)
	var filtered [][]string
	for _, policy := range allPolicies {
		matched := false
		for _, part := range policy {
			if contains(part, search) {
				matched = true
				break
			}
		}
		if matched || search == "" {
			filtered = append(filtered, policy)
		}
	}

	total := int32(len(filtered))

	// Pagination
	if pageSize <= 0 {
		return filtered, total, nil
	}

	start := (page - 1) * pageSize
	if start < 0 {
		start = 0
	}

	if start >= total {
		return [][]string{}, total, nil
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return filtered[start:end], total, nil
}

func (f *FakeCasbinRepo) GetEnforcer() *casbin.Enforcer {
	// Return nil for fake repo
	return nil
}

func (f *FakeCasbinRepo) ReloadPolicy(ctx context.Context) error {
	// Nothing to reload in fake repo
	return nil
}

func (f *FakeCasbinRepo) UpdatePolicy(ctx context.Context, oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error) {
	// Delete old policy
	if f.policies[oldSub] != nil && f.policies[oldSub][oldObj] != nil {
		delete(f.policies[oldSub][oldObj], oldAct)
		if len(f.policies[oldSub][oldObj]) == 0 {
			delete(f.policies[oldSub], oldObj)
		}
		if len(f.policies[oldSub]) == 0 {
			delete(f.policies, oldSub)
		}
	}

	// Add new policy
	if f.policies[newSub] == nil {
		f.policies[newSub] = make(map[string]map[string]bool)
	}
	if f.policies[newSub][newObj] == nil {
		f.policies[newSub][newObj] = make(map[string]bool)
	}
	f.policies[newSub][newObj][newAct] = true

	return true, nil
}

func (f *FakeCasbinRepo) DeleteRole(ctx context.Context, role string) (bool, error) {
	// Remove role from all users
	for user := range f.roles {
		delete(f.roles[user], role)
		if len(f.roles[user]) == 0 {
			delete(f.roles, user)
		}
	}

	// Remove policies for the role
	delete(f.policies, role)

	return true, nil
}

// contains checks if string a contains string b (case-sensitive)
func contains(a, b string) bool {
	return len(b) == 0 || (len(a) >= len(b) && a[:len(b)] == b)
}
