package compose

import (
	"bufio"
	"context"
	"fmt"
	"os/exec"
	"strings"
	"sync"
)

// Manager handles compose lifecycle and service discovery
type Manager struct {
	cmd        *ComposeCmd
	workDir    string
	composeFile string // optional -f flag

	mu       sync.RWMutex
	services []*Service
}

// NewManager creates a new compose manager
func NewManager(cmd *ComposeCmd, workDir string, composeFile string) *Manager {
	return &Manager{
		cmd:         cmd,
		workDir:     workDir,
		composeFile: composeFile,
	}
}

// baseArgs returns common args including -f if set
func (m *Manager) baseArgs() []string {
	if m.composeFile != "" {
		return []string{"-f", m.composeFile}
	}
	return nil
}

// DiscoverServices parses compose config to find service names
func (m *Manager) DiscoverServices(ctx context.Context) ([]*Service, error) {
	args := append(m.baseArgs(), "config", "--services")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return nil, fmt.Errorf("compose config failed: %s", string(exitErr.Stderr))
		}
		return nil, fmt.Errorf("compose config failed: %w", err)
	}

	var services []*Service
	scanner := bufio.NewScanner(strings.NewReader(string(output)))
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name != "" {
			services = append(services, &Service{
				Name:   name,
				Status: StatusUnknown,
			})
		}
	}

	m.mu.Lock()
	m.services = services
	m.mu.Unlock()

	return services, nil
}

// Up starts all services in detached mode
func (m *Manager) Up(ctx context.Context) error {
	args := append(m.baseArgs(), "up", "-d")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose up failed: %s", string(output))
	}
	return nil
}

// Down stops and removes all services
func (m *Manager) Down(ctx context.Context) error {
	args := append(m.baseArgs(), "down")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose down failed: %s", string(output))
	}
	return nil
}

// RestartService restarts a specific service
func (m *Manager) RestartService(ctx context.Context, name string) error {
	args := append(m.baseArgs(), "restart", name)
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose restart failed: %s", string(output))
	}
	return nil
}

// StopService stops a specific service
func (m *Manager) StopService(ctx context.Context, name string) error {
	args := append(m.baseArgs(), "stop", name)
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose stop failed: %s", string(output))
	}
	return nil
}

// StartService starts a specific service
func (m *Manager) StartService(ctx context.Context, name string) error {
	args := append(m.baseArgs(), "start", name)
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose start failed: %s", string(output))
	}
	return nil
}

// RestartAll restarts all services
func (m *Manager) RestartAll(ctx context.Context) error {
	args := append(m.baseArgs(), "restart")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose restart failed: %s", string(output))
	}
	return nil
}

// StopAll stops all services
func (m *Manager) StopAll(ctx context.Context) error {
	args := append(m.baseArgs(), "stop")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose stop failed: %s", string(output))
	}
	return nil
}

// StartAll starts all services
func (m *Manager) StartAll(ctx context.Context) error {
	args := append(m.baseArgs(), "start")
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("compose start failed: %s", string(output))
	}
	return nil
}

// LogsCmd returns a command that streams logs for a service
// Caller is responsible for starting and managing the process
func (m *Manager) LogsCmd(service string) *exec.Cmd {
	args := append(m.baseArgs(), "logs", "-f", "--no-log-prefix", service)
	cmd := m.cmd.Command(args...)
	cmd.Dir = m.workDir
	return cmd
}

// Services returns the current list of services
func (m *Manager) Services() []*Service {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.services
}
