package data

import (
"helloworld/internal/conf"

"github.com/hibiken/asynq"
)

func NewAsynqInspector(c *conf.Data) *asynq.Inspector {
	return asynq.NewInspector(asynq.RedisClientOpt{
Addr:     c.Redis.Addr,
Password: c.Redis.Password,
DB:       int(c.Redis.Db),
})
}
