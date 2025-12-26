package config

// ApplyEnv provides environment-variable overrides for configs.
import (
	"os"
	"strconv"
	"strings"
)

// ApplyEnv overrides selected config values from environment variables.
// Supported:
// KAFKA_BROKERS (comma-separated), KAFKA_GROUP
// TEMPORAL_ADDRESS, TEMPORAL_NAMESPACE, TEMPORAL_TASK_QUEUE
// POSTGRES_HOST, POSTGRES_PORT, POSTGRES_USER, POSTGRES_PASSWORD, POSTGRES_DB
func ApplyEnv(app *AppConfig, kafka *KafkaConfig, temporal *TemporalConfig) {
	if kafka != nil {
		if v := os.Getenv("KAFKA_BROKERS"); v != "" {
			kafka.Brokers = splitAndTrim(v)
		}
		if v := os.Getenv("KAFKA_GROUP"); v != "" {
			kafka.ConsumerGroup = v
		}
	}
	if temporal != nil {
		if v := os.Getenv("TEMPORAL_ADDRESS"); v != "" {
			temporal.Address = v
		}
		if v := os.Getenv("TEMPORAL_NAMESPACE"); v != "" {
			temporal.Namespace = v
		}
		if v := os.Getenv("TEMPORAL_TASK_QUEUE"); v != "" {
			temporal.TaskQueue = v
		}
	}
	if app != nil {
		if v := os.Getenv("POSTGRES_HOST"); v != "" {
			app.DB.Host = v
		}
		if v := os.Getenv("POSTGRES_PORT"); v != "" {
			if n, err := strconv.Atoi(v); err == nil {
				app.DB.Port = n
			}
		}
		if v := os.Getenv("POSTGRES_USER"); v != "" {
			app.DB.User = v
		}
		if v := os.Getenv("POSTGRES_PASSWORD"); v != "" {
			app.DB.Password = v
		}
		if v := os.Getenv("POSTGRES_DB"); v != "" {
			app.DB.Name = v
		}
	}
}

func splitAndTrim(v string) []string {
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}


