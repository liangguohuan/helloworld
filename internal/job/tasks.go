package job

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
)

// Task types
const (
	TypeSampleTask   = "sample:task"
	TypeCriticalTask = "critical:task"
	TypeLowTask      = "low:task"
)

// SampleTaskPayload represents the payload for the sample task
type SampleTaskPayload struct {
	UserID int64
	Data   string
}

// NewSampleTask creates a new sample task
func NewSampleTask(userID int64, data string) (*asynq.Task, error) {
	payload, err := json.Marshal(SampleTaskPayload{UserID: userID, Data: data})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeSampleTask, payload), nil
}

// HandleSampleTask processes the sample task
func HandleSampleTask(ctx context.Context, t *asynq.Task) error {
	var p SampleTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("Processing sample task for user %d: %s", p.UserID, p.Data)
	// Add business logic here
	return nil
}

// NewCriticalTask creates a new critical task
func NewCriticalTask(userID int64, data string) (*asynq.Task, error) {
	payload, err := json.Marshal(SampleTaskPayload{UserID: userID, Data: data})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeCriticalTask, payload), nil
}

// HandleCriticalTask processes the critical task
func HandleCriticalTask(ctx context.Context, t *asynq.Task) error {
	var p SampleTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("[CRITICAL] Processing task for user %d: %s", p.UserID, p.Data)
	return nil
}

// NewLowTask creates a new low task
func NewLowTask(userID int64, data string) (*asynq.Task, error) {
	payload, err := json.Marshal(SampleTaskPayload{UserID: userID, Data: data})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeLowTask, payload), nil
}

// HandleLowTask processes the low task
func HandleLowTask(ctx context.Context, t *asynq.Task) error {
	var p SampleTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("[LOW] Processing task for user %d: %s", p.UserID, p.Data)
	return nil
}
