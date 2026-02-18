package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/fatih/color"
	"golang.org/x/term"
)

// ClearScreen clears the terminal screen cross-platform
func ClearScreen() {
	if runtime.GOOS == "windows" {
		fmt.Print("\033[2J\033[H")
	} else {
		fmt.Print("\033c")
	}
}

// PrintASCIIBanner prints the TypeMaster ASCII art logo
func PrintASCIIBanner() {
	cyan := color.New(color.FgCyan, color.Bold)
	yellow := color.New(color.FgYellow, color.Bold)
	green := color.New(color.FgGreen)

	cyan.Println(`
  ████████╗██╗   ██╗██████╗ ███████╗
     ██╔══╝╚██╗ ██╔╝██╔══██╗██╔════╝
     ██║    ╚████╔╝ ██████╔╝█████╗  
     ██║     ╚██╔╝  ██╔═══╝ ██╔══╝  
     ██║      ██║   ██║     ███████╗ 
     ╚═╝      ╚═╝   ╚═╝     ╚══════╝`)

	yellow.Println(`  ███╗   ███╗ █████╗ ███████╗████████╗███████╗██████╗ 
  ████╗ ████║██╔══██╗██╔════╝╚══██╔══╝██╔════╝██╔══██╗
  ██╔████╔██║███████║███████╗   ██║   █████╗  ██████╔╝
  ██║╚██╔╝██║██╔══██║╚════██║   ██║   ██╔══╝  ██╔══██╗
  ██║ ╚═╝ ██║██║  ██║███████║   ██║   ███████╗██║  ██║
  ╚═╝     ╚═╝╚═╝  ╚═╝╚══════╝   ╚═╝   ╚══════╝╚═╝  ╚═╝`)

	green.Println("\n           ⌨️  Train Your Fingers. Master the Keys.\n")
}

// Beep sends a terminal bell character (audio cue where supported)
func Beep() {
	fmt.Print("\a")
}

// PrintDivider prints a styled divider line
func PrintDivider() {
	color.New(color.FgCyan).Println("  ──────────────────────────────────────────────────")
}

// Countdown displays a 3-2-1 countdown before the typing test begins
func Countdown() {
	yellow := color.New(color.FgYellow, color.Bold)
	green := color.New(color.FgGreen, color.Bold)

	fmt.Println()
	for i := 3; i >= 1; i-- {
		yellow.Printf("\r  Starting in %d...", i)
		time.Sleep(800 * time.Millisecond)
	}
	green.Print("\r  GO! Start typing now!         \n\n")
}

// ReadRawInput captures all keystrokes without requiring Enter,
// using raw terminal mode. Returns the string the user typed and
// the exact duration spent typing.
//
// Controls:
//   - Backspace removes the last character
//   - Enter / Ctrl+C / Escape ends input
//   - Timer starts on the very first keystroke
func ReadRawInput(target string) (string, time.Duration) {
	// Switch terminal to raw mode so we get each byte immediately
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		// Fallback: read a full line (Enter required)
		return readLineInput(target)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var typed []rune
	var startTime time.Time
	started := false
	targetRunes := []rune(target)

	buf := make([]byte, 1)

	for {
		_, err := os.Stdin.Read(buf)
		if err != nil {
			break
		}

		b := buf[0]

		// Start timer on first real keystroke
		if !started {
			startTime = time.Now()
			started = true
		}

		switch {
		case b == 13 || b == 10: // Enter
			goto done

		case b == 3 || b == 27: // Ctrl+C or Escape
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println("\n\n  [Session cancelled]")
			os.Exit(0)

		case b == 127 || b == 8: // Backspace / Delete
			if len(typed) > 0 {
				typed = typed[:len(typed)-1]
			}

		default:
			// Only printable ASCII
			if b >= 32 && b < 127 {
				typed = append(typed, rune(b))
			}
		}

		// Re-render the line in place
		fmt.Print("\r  ")
		fmt.Print(ColorDiff(target, string(typed)))
		// Pad remaining target chars shown as underscores for context
		remaining := len(targetRunes) - len(typed)
		if remaining < 0 {
			remaining = 0
		}
		_ = remaining
		fmt.Print("  ") // clear trailing chars

		// Auto-finish when user has typed as many chars as the target
		if len(typed) >= len(targetRunes) {
			goto done
		}
	}

done:
	duration := time.Duration(0)
	if started {
		duration = time.Since(startTime)
	}
	return string(typed), duration
}

// readLineInput is a fallback that reads a full line (used if raw mode fails)
func readLineInput(target string) (string, time.Duration) {
	color.New(color.FgYellow).Println("  (Raw mode unavailable — type your answer and press Enter)")
	fmt.Print("  > ")
	start := time.Now()
	var input string
	fmt.Scanln(&input)
	duration := time.Since(start)
	return input, duration
}

// PressEnterToContinue waits for the user to press Enter before proceeding
func PressEnterToContinue() {
	color.New(color.FgCyan, color.Faint).Print("\n  Press [Enter] to continue...")
	// We need to flush any leftover newlines from previous reads first
	fmt.Scanln()
}

// TimedSession runs a countdown-clock typing session (30s or 60s modes).
// The user types freely; the session ends when time expires or Enter is pressed.
func TimedSession(target string, limitSeconds int) (string, time.Duration) {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		return readLineInput(target)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	var typed []rune
	startTime := time.Now()
	deadline := startTime.Add(time.Duration(limitSeconds) * time.Second)
	targetRunes := []rune(target)

	buf := make([]byte, 1)
	done := make(chan struct{})

	// Timer goroutine: refreshes countdown display every second
	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(200 * time.Millisecond):
				remaining := time.Until(deadline)
				if remaining <= 0 {
					close(done)
					return
				}
				secs := int(remaining.Seconds()) + 1
				// Move cursor to start of line and reprint
				fmt.Printf("\r  ⏱  %02ds  %s  ", secs, ColorDiff(target, string(typed)))
			}
		}
	}()

	for {
		// Non-blocking check: has time run out?
		select {
		case <-done:
			goto finish
		default:
		}

		if time.Now().After(deadline) {
			goto finish
		}

		os.Stdin.Read(buf)
		b := buf[0]

		switch {
		case b == 13 || b == 10:
			goto finish
		case b == 3 || b == 27:
			term.Restore(int(os.Stdin.Fd()), oldState)
			fmt.Println("\n\n  [Session cancelled]")
			os.Exit(0)
		case b == 127 || b == 8:
			if len(typed) > 0 {
				typed = typed[:len(typed)-1]
			}
		default:
			if b >= 32 && b < 127 {
				typed = append(typed, rune(b))
			}
		}

		if len(typed) >= len(targetRunes) {
			goto finish
		}
	}

finish:
	select {
	case <-done:
	default:
		close(done)
	}
	actual := time.Since(startTime)
	if actual > time.Duration(limitSeconds)*time.Second {
		actual = time.Duration(limitSeconds) * time.Second
	}
	return string(typed), actual
}
