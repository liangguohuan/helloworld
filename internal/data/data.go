package data

import (
	"context"
	"helloworld/internal/conf"
	"helloworld/internal/data/ent"
	"helloworld/internal/data/ent/migrate"
	"helloworld/internal/data/sqllogger"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"

	_ "github.com/lib/pq"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewUserRepo, NewCompanyRepo, NewCasbinRepo, NewRoleRepo, NewAsynqClient, NewAsynqInspector)

// Data .
type Data struct {
	db        *ent.Client
	redisAddr string
}

func (d *Data) RedisAddr() string {
	return d.redisAddr
}

// EntClient returns the ent client for GraphQL integration.
func (d *Data) EntClient() *ent.Client {
	return d.db
}

// NewData .
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	var client *ent.Client
	var err error

	// Enable SQL query logging only if debug mode is enabled
	if c.Database.Debug {
		drv, err := entsql.Open(c.Database.Driver, c.Database.Source)
		if err != nil {
			return nil, nil, err
		}

		// Wrap the driver with our logging driver
		logDir := "logs/sql"
		myDriver := sqllogger.NewDriver(dialect.DebugWithContext(drv, func(ctx context.Context, i ...interface{}) {
			// Optional: keep standard debug logging if needed, or disable it since we have our own
			// For now, we rely on our driver for logging
		}), logDir)

		client = ent.NewClient(ent.Driver(myDriver))
		log.NewHelper(logger).Info("SQL debug logging enabled with robust interpolation")
	} else {
		// Non-debug mode
		client, err = ent.Open(c.Database.Driver, c.Database.Source)
		if err != nil {
			return nil, nil, err
		}
	}

	// Run the auto migration tool with options to handle existing schema
	if err := client.Schema.Create(
		context.Background(),
		migrate.WithDropIndex(false),
		migrate.WithDropColumn(false),
		// Enable global unique ID for Relay Node interface
		// migrate.WithGlobalUniqueID(false),
	); err != nil {
		log.NewHelper(logger).Errorf("failed creating schema resources: %v", err)
	}

	d := &Data{
		db:        client,
		redisAddr: c.Redis.Addr,
	}
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
		if err := d.db.Close(); err != nil {
			log.NewHelper(logger).Error(err)
		}
	}
	return d, cleanup, nil
}
