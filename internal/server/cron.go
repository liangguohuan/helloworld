package server

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/robfig/cron/v3"
)

type CronServer struct {
	c   *cron.Cron
	log *log.Helper
}

func NewCronServer(logger log.Logger) *CronServer {
	c := cron.New(cron.WithSeconds())
	l := log.NewHelper(logger)
	s := &CronServer{
		c:   c,
		log: l,
	}

	// Register a sample job
	_, err := c.AddFunc("*/10 * * * * *", func() {
		l.Info("Cron job running... every 10 seconds")
	})
	if err != nil {
		l.Errorf("Failed to add cron job: %v", err)
	}

	return s
}

func (s *CronServer) Start(ctx context.Context) error {
	s.log.Info("Starting Cron Server")
	s.c.Start()
	return nil
}

func (s *CronServer) Stop(ctx context.Context) error {
	s.log.Info("Stopping Cron Server")
	ctx = s.c.Stop()
	<-ctx.Done()
	return nil
}
