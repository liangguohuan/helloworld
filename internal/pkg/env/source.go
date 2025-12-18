package env

import (
	"os"
	"strings"

	"github.com/go-kratos/kratos/v2/config"
)

// Source implements config.Source for environment variables
type Source struct {
	prefix string
}

// NewSource creates a new environment variable config source
// prefix: Environment variable prefix (e.g., "APP_")
func NewSource(prefix string) config.Source {
	return &Source{prefix: prefix}
}

// Load implements config.Source
func (s *Source) Load() ([]*config.KeyValue, error) {
	var kvs []*config.KeyValue
	for _, env := range os.Environ() {
		key, value, found := strings.Cut(env, "=")
		if !found || key == "" {
			continue
		}

		// Apply prefix filtering
		if s.prefix != "" && !strings.HasPrefix(key, s.prefix) {
			continue
		}

		// Remove prefix and convert to config key format
		configKey := strings.TrimPrefix(key, s.prefix)
		configKey = strings.ToLower(configKey)
		configKey = strings.ReplaceAll(configKey, "_", ".")

		kvs = append(kvs, &config.KeyValue{
			Key:   configKey,
			Value: []byte(value),
		})
	}
	return kvs, nil
}

// Watch implements config.Source
func (s *Source) Watch() (config.Watcher, error) {
	// Environment variables don't typically change at runtime
	// Return a watcher that immediately closes
	return &closedWatcher{}, nil
}

// closedWatcher implements config.Watcher but is already closed
type closedWatcher struct{}

func (w *closedWatcher) Next() ([]*config.KeyValue, error) {
	// Return nil to indicate no more changes
	return nil, nil
}

func (w *closedWatcher) Stop() error {
	return nil
}
