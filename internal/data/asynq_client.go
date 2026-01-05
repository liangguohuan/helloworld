package data

import (
	"helloworld/internal/conf"

	"github.com/hibiken/asynq"
)

func NewAsynqClient(c *conf.Data) *asynq.Client {
	return asynq.NewClient(asynq.RedisClientOpt{
		Addr:     c.Redis.Addr,
		Password: c.Redis.Password,
		DB:       int(c.Redis.Db),
	})
}
