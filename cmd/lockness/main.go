// Command lockness is a fully local, minimal TUI AI harness.
//
// The entrypoint stays deliberately thin: parse flags, load the
// configuration, hand everything to the UI package. All behaviour lives
// under internal/.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/Detroix23/lockness/internal/config"
	"github.com/Detroix23/lockness/internal/ui"
)

// Reports a fatal startup or interface error and exits with status 1.
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "(X) main() lockness top error :", err)
		os.Exit(1)
	}
}

// Parses flags, loads the configuration, and starts the Bubble Tea program.
func run() error {
	configPath := flag.String("config", "", "path to the config file (default: XDG config dir, overrides LOCKNESS_CONFIG)")
	flag.Parse()

	if *configPath != "" {
		if err := os.Setenv(config.CONFIGURATION_PATH, *configPath); err != nil {
			return fmt.Errorf("set config path: %w", err)
		}
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	program := tea.NewProgram(ui.New(cfg))
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run interface: %w", err)
	}
	return nil
}
