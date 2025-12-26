package metrics

// Prometheus counters for task lifecycle events and a registry helper.
import "github.com/prometheus/client_golang/prometheus"

var (
	TaskStarted = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "workflow_task_started_total",
		Help: "Count of tasks published to workers",
	})
	TaskCompleted = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "workflow_task_completed_total",
		Help: "Count of task completion events",
	})
)

// Registry returns a Prometheus registry with default metrics registered.
func Registry() *prometheus.Registry {
	r := prometheus.NewRegistry()
	r.MustRegister(TaskStarted, TaskCompleted)
	return r
}


