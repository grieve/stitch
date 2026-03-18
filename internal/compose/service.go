package compose

// ServiceStatus represents the current state of a service
type ServiceStatus string

const (
	StatusUnknown  ServiceStatus = "unknown"
	StatusStarting ServiceStatus = "starting"
	StatusRunning  ServiceStatus = "running"
	StatusStopped  ServiceStatus = "stopped"
	StatusError    ServiceStatus = "error"
)

// Service represents a compose service
type Service struct {
	Name     string
	Status   ServiceStatus
	ExitCode int
}
