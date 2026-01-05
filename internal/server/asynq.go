package server

import (
	"context"

	"helloworld/internal/conf"
	"helloworld/internal/job"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
)

type AsynqServer struct {
	server *asynq.Server
	mux    *asynq.ServeMux
}

func NewAsynqServer(c *conf.Data, logger log.Logger) *AsynqServer {
	srv := asynq.NewServer(
		asynq.RedisClientOpt{
			Addr:     c.Redis.Addr,
			Password: c.Redis.Password,
			DB:       int(c.Redis.Db),
		},
		asynq.Config{
			Concurrency: 10,
			Queues: map[string]int{
				"critical": 6,
				"default":  3,
				"low":      1,
			},
		},
	)

	mux := asynq.NewServeMux()
	mux.HandleFunc(job.TypeDefaultTask, job.HandleDefaultTask)
	mux.HandleFunc(job.TypeCriticalTask, job.HandleCriticalTask)
	mux.HandleFunc(job.TypeLowTask, job.HandleLowTask)

	return &AsynqServer{
		server: srv,
		mux:    mux,
	}
}

func (s *AsynqServer) Start(ctx context.Context) error {
	log.Info("Asynq server starting")
	return s.server.Run(s.mux)
}

func (s *AsynqServer) Stop(ctx context.Context) error {
	log.Info("Asynq server stopping")
	s.server.Shutdown()
	return nil
}

// Route returns the mux to register handlers
func (s *AsynqServer) Route() *asynq.ServeMux {
	return s.mux
}
