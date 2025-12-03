package data

import (
	"context"
	"helloworld/app/user/internal/conf"
	"helloworld/app/user/internal/data/ent"
	"helloworld/app/user/internal/data/ent/migrate"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	_ "github.com/lib/pq"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewCompanyRepo, NewCasbinRepo, NewRoleRepo)

// Data .
type Data struct {
	db *ent.Client
}

// NewData .
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	client, err := ent.Open(c.Database.Driver, c.Database.Source)
	if err != nil {
		return nil, nil, err
	}

	// Enable SQL query logging
	client = client.Debug()

	// Run the auto migration tool with options to handle existing schema
	if err := client.Schema.Create(
		context.Background(),
		migrate.WithDropIndex(false),
		migrate.WithDropColumn(false),
		migrate.WithGlobalUniqueID(false),
	); err != nil {
		log.NewHelper(logger).Errorf("failed creating schema resources: %v", err)
	}

	d := &Data{
		db: client,
	}
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
		if err := d.db.Close(); err != nil {
			log.NewHelper(logger).Error(err)
		}
	}
	return d, cleanup, nil
}
