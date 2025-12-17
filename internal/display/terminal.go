package display

import (
	"fmt"
	"os"

	"golang.org/x/term"
)

const MinWidth = 120

// GetTerminalSize returns the terminal width and height
func GetTerminalSize() (width, height int, err error) {
	width, height, err = term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 0, 0, fmt.Errorf("failed to get terminal size: %w", err)
	}
	return width, height, nil
}

// CheckWidth verifies the terminal is wide enough for side-by-side display
func CheckWidth() error {
	width, _, err := GetTerminalSize()
	if err != nil {
		return err
	}

	if width < MinWidth {
		return fmt.Errorf("terminal too narrow (%d chars). Please resize to at least %d chars wide for side-by-side view", width, MinWidth)
	}

	return nil
}
