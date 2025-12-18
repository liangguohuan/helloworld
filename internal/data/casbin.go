package data

import (
	"context"
	"helloworld/internal/biz"
	"helloworld/internal/conf"
	"strings"

	_ "embed"

	"github.com/casbin/casbin/v2"
	"github.com/casbin/casbin/v2/model"
	entadapter "github.com/casbin/ent-adapter"
	"github.com/go-kratos/kratos/v2/log"
)

//go:embed rbac_model.conf
var rbacModel string

type casbinRepo struct {
	data     *Data
	enforcer *casbin.Enforcer
	log      *log.Helper
}

// NewCasbinRepo creates a new Casbin repository
func NewCasbinRepo(data *Data, c *conf.Data, logger log.Logger) (biz.CasbinRepo, error) {
	// Initialize Ent adapter with DSN
	adapter, err := entadapter.NewAdapter(c.Database.Driver, c.Database.Source)
	if err != nil {
		return nil, err
	}

	// Load model from embedded string
	m, err := model.NewModelFromString(rbacModel)
	if err != nil {
		return nil, err
	}

	enforcer, err := casbin.NewEnforcer(m, adapter)
	if err != nil {
		return nil, err
	}

	// Load policies from database
	if err := enforcer.LoadPolicy(); err != nil {
		return nil, err
	}

	return &casbinRepo{
		data:     data,
		enforcer: enforcer,
		log:      log.NewHelper(logger),
	}, nil
}

func (r *casbinRepo) Enforce(ctx context.Context, sub, obj, act string) (bool, error) {
	return r.enforcer.Enforce(sub, obj, act)
}

func (r *casbinRepo) AddRoleForUser(ctx context.Context, user, role string) (bool, error) {
	added, err := r.enforcer.AddRoleForUser(user, role)
	if err != nil {
		return false, err
	}
	if added {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return added, nil
}

func (r *casbinRepo) DeleteRoleForUser(ctx context.Context, user, role string) (bool, error) {
	deleted, err := r.enforcer.DeleteRoleForUser(user, role)
	if err != nil {
		return false, err
	}
	if deleted {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return deleted, nil
}

func (r *casbinRepo) GetRolesForUser(ctx context.Context, user string) ([]string, error) {
	return r.enforcer.GetRolesForUser(user)
}

func (r *casbinRepo) GetRolesForUsers(ctx context.Context, users []string) (map[string][]string, error) {
	result := make(map[string][]string, len(users))
	for _, user := range users {
		roles, err := r.enforcer.GetRolesForUser(user)
		if err != nil {
			return nil, err
		}
		result[user] = roles
	}
	return result, nil
}

func (r *casbinRepo) AddPolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	added, err := r.enforcer.AddPolicy(sub, obj, act)
	if err != nil {
		return false, err
	}
	if added {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return added, nil
}

func (r *casbinRepo) DeletePolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	deleted, err := r.enforcer.RemovePolicy(sub, obj, act)
	if err != nil {
		return false, err
	}
	if deleted {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return deleted, nil
}

func (r *casbinRepo) GetPolicy(ctx context.Context) ([][]string, error) {
	return r.enforcer.GetPolicy()
}

func (r *casbinRepo) GetFilteredPolicy(ctx context.Context, page, pageSize int32, search string) ([][]string, int32, error) {
	allPolicies, err := r.enforcer.GetPolicy()
	if err != nil {
		return nil, 0, err
	}

	// Apply search filter if provided
	var filteredPolicies [][]string
	if search != "" {
		searchLower := strings.ToLower(search)
		for _, policy := range allPolicies {
			if len(policy) >= 3 {
				subject := strings.ToLower(policy[0])
				object := strings.ToLower(policy[1])
				action := strings.ToLower(policy[2])

				if strings.Contains(subject, searchLower) ||
					strings.Contains(object, searchLower) ||
					strings.Contains(action, searchLower) {
					filteredPolicies = append(filteredPolicies, policy)
				}
			}
		}
	} else {
		filteredPolicies = allPolicies
	}

	total := int32(len(filteredPolicies))

	// If page size is 0 or negative, return all
	if pageSize <= 0 {
		return filteredPolicies, total, nil
	}

	// Calculate start and end indices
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

	return filteredPolicies[start:end], total, nil
}

func (r *casbinRepo) GetEnforcer() *casbin.Enforcer {
	return r.enforcer
}

func (r *casbinRepo) ReloadPolicy(ctx context.Context) error {
	return r.enforcer.LoadPolicy()
}

func (r *casbinRepo) UpdatePolicy(ctx context.Context, oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error) {
	updated, err := r.enforcer.UpdatePolicy(
		[]string{oldSub, oldObj, oldAct},
		[]string{newSub, newObj, newAct},
	)
	if err != nil {
		return false, err
	}
	if updated {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return updated, nil
}

func (r *casbinRepo) DeleteRole(ctx context.Context, role string) (bool, error) {
	deleted, err := r.enforcer.DeleteRole(role)
	if err != nil {
		return false, err
	}
	if deleted {
		if err := r.enforcer.SavePolicy(); err != nil {
			return false, err
		}
	}
	return deleted, nil
}
