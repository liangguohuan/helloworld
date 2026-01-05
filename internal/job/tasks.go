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
	TypeDefaultTask  = "default:task"
	TypeCriticalTask = "critical:task"
	TypeLowTask      = "low:task"
)

// DefaultTaskPayload represents the payload for the default task
type DefaultTaskPayload struct {
	UserID int64
	Data   string
	Tags   []string
}

// NewDefaultTask creates a new default task
func NewDefaultTask(userID int64, data string, tags ...string) (*asynq.Task, error) {
	payload, err := json.Marshal(DefaultTaskPayload{UserID: userID, Data: data, Tags: tags})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeDefaultTask, payload), nil
}

// HandleDefaultTask processes the default task
func HandleDefaultTask(ctx context.Context, t *asynq.Task) error {
	var p DefaultTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("Processing default task for user %d: %s", p.UserID, p.Data)
	// Add business logic here
	return nil
}

// NewCriticalTask creates a new critical task
func NewCriticalTask(userID int64, data string, tags ...string) (*asynq.Task, error) {
	payload, err := json.Marshal(DefaultTaskPayload{UserID: userID, Data: data, Tags: tags})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeCriticalTask, payload), nil
}

// HandleCriticalTask processes the critical task
func HandleCriticalTask(ctx context.Context, t *asynq.Task) error {
	var p DefaultTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("[CRITICAL] Processing task for user %d: %s", p.UserID, p.Data)
	return nil
}

// NewLowTask creates a new low task
func NewLowTask(userID int64, data string, tags ...string) (*asynq.Task, error) {
	payload, err := json.Marshal(DefaultTaskPayload{UserID: userID, Data: data, Tags: tags})
	if err != nil {
		return nil, err
	}
	return asynq.NewTask(TypeLowTask, payload), nil
}

// HandleLowTask processes the low task
func HandleLowTask(ctx context.Context, t *asynq.Task) error {
	var p DefaultTaskPayload
	if err := json.Unmarshal(t.Payload(), &p); err != nil {
		return fmt.Errorf("json.Unmarshal failed: %v: %w", err, asynq.SkipRetry)
	}
	log.Infof("[LOW] Processing task for user %d: %s", p.UserID, p.Data)
	return nil
}
