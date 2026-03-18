package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/grieve/stitch/internal/compose"
	"github.com/grieve/stitch/internal/tui"
)

const (
	defaultBufferSize = 10000
	version           = "0.1.0"
)

func main() {
	var (
		composeFile string
		bufferSize  int
		showVersion bool
	)

	flag.StringVar(&composeFile, "f", "", "Compose file (default: auto-detect)")
	flag.IntVar(&bufferSize, "buffer", defaultBufferSize, "Log buffer size per service")
	flag.BoolVar(&showVersion, "version", false, "Show version")
	flag.Parse()

	if showVersion {
		fmt.Printf("stitch %s\n", version)
		os.Exit(0)
	}

	// Get working directory
	workDir, err := os.Getwd()
	if err != nil {
		fatalf("Failed to get working directory: %v", err)
	}

	// Detect compose command
	composeCmd, err := compose.Detect()
	if err != nil {
		fatalf("%v", err)
	}
	fmt.Printf("Using %s\n", composeCmd.Name)

	// Create compose manager
	manager := compose.NewManager(composeCmd, workDir, composeFile)

	// Discover services
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	services, err := manager.DiscoverServices(ctx)
	cancel()
	if err != nil {
		fatalf("Failed to discover services: %v", err)
	}

	if len(services) == 0 {
		fatalf("No services found in compose file")
	}

	fmt.Printf("Found %d services: ", len(services))
	for i, s := range services {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Print(s.Name)
	}
	fmt.Println()

	// Start services
	fmt.Println("Starting services...")
	ctx, cancel = context.WithTimeout(context.Background(), 120*time.Second)
	err = manager.Up(ctx)
	cancel()
	if err != nil {
		fatalf("Failed to start services: %v", err)
	}

	// Create and run TUI
	app := tui.NewApp(manager, bufferSize)
	p := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fatalf("Error running TUI: %v", err)
	}
}

func fatalf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "stitch: "+format+"\n", args...)
	os.Exit(1)
}
