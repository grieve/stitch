package logs

import (
	"bufio"
	"context"
	"os/exec"
	"sync"
)

// Collector captures log output from a command and stores it in a buffer
type Collector struct {
	service string
	buffer  *RingBuffer
	cmd     *exec.Cmd

	mu      sync.Mutex
	running bool
	cancel  context.CancelFunc
}

// NewCollector creates a collector for a service
func NewCollector(service string, bufferSize int) *Collector {
	return &Collector{
		service: service,
		buffer:  NewRingBuffer(bufferSize),
	}
}

// Service returns the service name
func (c *Collector) Service() string {
	return c.service
}

// Buffer returns the log buffer
func (c *Collector) Buffer() *RingBuffer {
	return c.buffer
}

// Start begins collecting logs from the given command
// The command should be configured but not started
func (c *Collector) Start(cmd *exec.Cmd) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.running {
		return nil
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}

	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	c.cmd = cmd
	c.running = true

	// Create a context for cancellation
	ctx, cancel := context.WithCancel(context.Background())
	c.cancel = cancel

	// Goroutine to read stdout
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			default:
				c.buffer.Append(scanner.Text())
			}
		}
	}()

	// Goroutine to read stderr
	go func() {
		scanner := bufio.NewScanner(stderr)
		for scanner.Scan() {
			select {
			case <-ctx.Done():
				return
			default:
				c.buffer.Append(scanner.Text())
			}
		}
	}()

	// Goroutine to wait for process exit
	go func() {
		cmd.Wait()
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	}()

	return nil
}

// Stop terminates log collection
func (c *Collector) Stop() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.running {
		return
	}

	if c.cancel != nil {
		c.cancel()
	}

	if c.cmd != nil && c.cmd.Process != nil {
		c.cmd.Process.Kill()
	}

	c.running = false
}

// IsRunning returns whether the collector is actively collecting
func (c *Collector) IsRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

// LineCount returns the number of collected lines
func (c *Collector) LineCount() int {
	return c.buffer.Len()
}
