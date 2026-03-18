package compose

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// ComposeCmd represents a detected compose command
type ComposeCmd struct {
	// Args is the command split into executable and subcommand
	// e.g., ["docker", "compose"] or ["podman-compose"]
	Args []string
	// Name is a friendly name for display
	Name string
}

// Command returns the full command with additional args appended
func (c *ComposeCmd) Command(args ...string) *exec.Cmd {
	fullArgs := append(c.Args[1:], args...)
	return exec.Command(c.Args[0], fullArgs...)
}

// candidates in order of preference
var candidates = []struct {
	args []string
	name string
}{
	{[]string{"docker", "compose"}, "Docker Compose v2"},
	{[]string{"docker-compose"}, "Docker Compose v1"},
	{[]string{"podman", "compose"}, "Podman Compose"},
	{[]string{"podman-compose"}, "podman-compose"},
}

// Detect finds a working compose command.
// Checks STITCH_COMPOSE_CMD env var first, then falls through candidates.
func Detect() (*ComposeCmd, error) {
	// Check env override first
	if override := os.Getenv("STITCH_COMPOSE_CMD"); override != "" {
		args := strings.Fields(override)
		if len(args) == 0 {
			return nil, fmt.Errorf("STITCH_COMPOSE_CMD is empty")
		}
		if checkCommand(args) {
			return &ComposeCmd{Args: args, Name: "custom (" + override + ")"}, nil
		}
		return nil, fmt.Errorf("STITCH_COMPOSE_CMD=%q is not a valid compose command", override)
	}

	// Try each candidate
	for _, c := range candidates {
		if checkCommand(c.args) {
			return &ComposeCmd{Args: c.args, Name: c.name}, nil
		}
	}

	// Nothing worked
	tried := make([]string, len(candidates))
	for i, c := range candidates {
		tried[i] = strings.Join(c.args, " ")
	}
	return nil, fmt.Errorf("no compose command found. Tried: %s\nSet STITCH_COMPOSE_CMD to override", strings.Join(tried, ", "))
}

// checkCommand runs "<cmd> version" and returns true if it succeeds
func checkCommand(args []string) bool {
	var cmd *exec.Cmd
	if len(args) == 1 {
		cmd = exec.Command(args[0], "version")
	} else {
		fullArgs := append(args[1:], "version")
		cmd = exec.Command(args[0], fullArgs...)
	}
	return cmd.Run() == nil
}
