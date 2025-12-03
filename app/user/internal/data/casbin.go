package data

import (
	"helloworld/app/user/internal/biz"
	"helloworld/app/user/internal/conf"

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

func (r *casbinRepo) Enforce(sub, obj, act string) (bool, error) {
	return r.enforcer.Enforce(sub, obj, act)
}

func (r *casbinRepo) AddRoleForUser(user, role string) (bool, error) {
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

func (r *casbinRepo) DeleteRoleForUser(user, role string) (bool, error) {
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

func (r *casbinRepo) GetRolesForUser(user string) ([]string, error) {
	return r.enforcer.GetRolesForUser(user)
}

func (r *casbinRepo) AddPolicy(sub, obj, act string) (bool, error) {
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

func (r *casbinRepo) DeletePolicy(sub, obj, act string) (bool, error) {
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

func (r *casbinRepo) GetPolicy() ([][]string, error) {
	return r.enforcer.GetPolicy()
}

func (r *casbinRepo) GetEnforcer() *casbin.Enforcer {
	return r.enforcer
}

func (r *casbinRepo) ReloadPolicy() error {
	return r.enforcer.LoadPolicy()
}

func (r *casbinRepo) UpdatePolicy(oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error) {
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
