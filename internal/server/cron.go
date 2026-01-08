package server

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/robfig/cron/v3"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type CronServer struct {
	c      *cron.Cron
	log    *log.Helper
	tracer trace.Tracer
}

func NewCronServer(logger log.Logger) *CronServer {
	c := cron.New(cron.WithSeconds())
	l := log.NewHelper(logger)
	s := &CronServer{
		c:      c,
		log:    l,
		tracer: otel.Tracer("helloworld-cron"), // Use distinct service name for Cron tracing
	}

	// Register a sample job with tracing
	_, err := c.AddFunc("*/10 * * * * *", s.tracedJob("sample-job", func() {
		l.Info("Cron job running... every 10 seconds")
	}))
	if err != nil {
		l.Errorf("Failed to add cron job: %v", err)
	}

	return s
}

// tracedJob wraps a job function with OpenTelemetry tracing
func (s *CronServer) tracedJob(jobName string, jobFunc func()) func() {
	return func() {
		// Create a new context for this job execution
		ctx := context.Background()

		// Start a new span for the cron job
		ctx, span := s.tracer.Start(ctx, "cron.job.execute",
			trace.WithSpanKind(trace.SpanKindInternal),
			trace.WithAttributes(
				attribute.String("component", "cron-scheduler"),
				attribute.String("job.name", jobName),
			),
		)
		defer span.End()

		// Execute the job and capture any panics
		defer func() {
			if r := recover(); r != nil {
				err := r.(error)
				span.RecordError(err)
				span.SetStatus(codes.Error, "cron job panicked")
				s.log.Errorf("Cron job %s panicked: %v", jobName, r)
			}
		}()

		// Log job start
		span.AddEvent("job.started")
		s.log.Infof("Starting cron job: %s", jobName)

		// Execute the actual job
		jobFunc()

		// Log job completion
		span.AddEvent("job.completed")
		span.SetStatus(codes.Ok, "cron job completed successfully")
		s.log.Infof("Completed cron job: %s", jobName)
	}
}

// AddTracedJob adds a new cron job with tracing support
func (s *CronServer) AddTracedJob(spec string, jobName string, jobFunc func(context.Context) error) (cron.EntryID, error) {
	wrappedJob := func() {
		// Create a new context for this job execution
		ctx := context.Background()

		// Start a new span for the cron job
		ctx, span := s.tracer.Start(ctx, "cron.job.execute",
			trace.WithSpanKind(trace.SpanKindInternal),
			trace.WithAttributes(
				attribute.String("component", "cron-scheduler"),
				attribute.String("job.name", jobName),
				attribute.String("job.spec", spec),
			),
		)
		defer span.End()

		// Execute the job and capture errors
		defer func() {
			if r := recover(); r != nil {
				span.RecordError(r.(error))
				span.SetStatus(codes.Error, "cron job panicked")
				s.log.Errorf("Cron job %s panicked: %v", jobName, r)
			}
		}()

		// Log job start
		span.AddEvent("job.started")
		s.log.Infof("Starting cron job: %s", jobName)

		// Execute the actual job with context
		if err := jobFunc(ctx); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
			s.log.Errorf("Cron job %s failed: %v", jobName, err)
			return
		}

		// Log job completion
		span.AddEvent("job.completed")
		span.SetStatus(codes.Ok, "cron job completed successfully")
		s.log.Infof("Completed cron job: %s", jobName)
	}

	return s.c.AddFunc(spec, wrappedJob)
}

func (s *CronServer) Start(ctx context.Context) error {
	// Create a span for server startup
	_, span := s.tracer.Start(ctx, "cron.server.start",
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(
			attribute.String("component", "cron-scheduler"),
		),
	)
	defer span.End()

	s.log.Info("Starting Cron Server")
	s.c.Start()

	span.SetStatus(codes.Ok, "cron server started")
	return nil
}

func (s *CronServer) Stop(ctx context.Context) error {
	// Create a span for server shutdown
	_, span := s.tracer.Start(ctx, "cron.server.stop",
		trace.WithSpanKind(trace.SpanKindServer),
		trace.WithAttributes(
			attribute.String("component", "cron-scheduler"),
		),
	)
	defer span.End()

	s.log.Info("Stopping Cron Server")
	ctx = s.c.Stop()
	<-ctx.Done()

	span.SetStatus(codes.Ok, "cron server stopped")
	return nil
}
