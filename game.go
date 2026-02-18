package main

import (
	"fmt"
	"strings"
	"time"

	"github.com/fatih/color"
)

// GameMode controls how the session ends
type GameMode int

const (
	ModeNormal GameMode = iota // Ends when user finishes typing target text
	Mode30Sec                  // Ends after 30 seconds
	Mode60Sec                  // Ends after 60 seconds
)

// GameSession holds all state for a single typing game
type GameSession struct {
	Difficulty Difficulty
	Mode       GameMode
	Target     string
	Typed      string
	Duration   time.Duration
	Result     GameResult
}

// NewGameSession creates and initialises a new game session
func NewGameSession(diff Difficulty, mode GameMode) *GameSession {
	return &GameSession{
		Difficulty: diff,
		Mode:       mode,
		Target:     GetParagraph(diff),
	}
}

// Run executes a full typing game session: display prompt → capture input → show results
func (g *GameSession) Run() {
	ClearScreen()
	g.printHeader()
	g.printPrompt()
	g.captureInput()
	g.analyseAndDisplay()
}

// printHeader shows difficulty, mode badge and instructions
func (g *GameSession) printHeader() {
	cyan := color.New(color.FgCyan, color.Bold)
	yellow := color.New(color.FgYellow)

	cyan.Printf("\n  ⌨️  TYPING TEST  │  Difficulty: %s", g.Difficulty.String())
	switch g.Mode {
	case Mode30Sec:
		yellow.Printf("  │  Mode: ⏱ 30-Second Sprint\n")
	case Mode60Sec:
		yellow.Printf("  │  Mode: ⏱ 60-Second Marathon\n")
	default:
		yellow.Printf("  │  Mode: Classic\n")
	}
	PrintDivider()
	color.New(color.FgWhite, color.Faint).Println("  Type the text below. Backspace works. Press Enter when done.\n")
}

// printPrompt shows the target text to type
func (g *GameSession) printPrompt() {
	color.New(color.FgWhite, color.Bold).Println("  📄 Your prompt:")
	fmt.Println()

	// Wrap long lines for readability
	words := strings.Fields(g.Target)
	lineLen := 0
	fmt.Print("  ")
	for _, w := range words {
		if lineLen+len(w)+1 > 70 && lineLen > 0 {
			fmt.Println()
			fmt.Print("  ")
			lineLen = 0
		}
		color.New(color.FgYellow).Printf("%s ", w)
		lineLen += len(w) + 1
	}
	fmt.Println()
	fmt.Println()
	PrintDivider()
}

// captureInput handles the countdown and actual keystroke capture
func (g *GameSession) captureInput() {
	Countdown()

	color.New(color.FgGreen, color.Bold).Print("  > ")

	switch g.Mode {
	case Mode30Sec:
		color.New(color.FgYellow).Println("  Timed: 30 seconds. Type as much as you can!")
		fmt.Print("\r  ⏱  30s  ")
		g.Typed, g.Duration = TimedSession(g.Target, 30)
	case Mode60Sec:
		color.New(color.FgYellow).Println("  Timed: 60 seconds. Type as much as you can!")
		fmt.Print("\r  ⏱  60s  ")
		g.Typed, g.Duration = TimedSession(g.Target, 60)
	default:
		g.Typed, g.Duration = ReadRawInput(g.Target)
	}

	fmt.Println()
}

// analyseAndDisplay computes analytics and shows the results screen
func (g *GameSession) analyseAndDisplay() {
	// Compute metrics
	g.Result = CalculateAnalytics(g.Target, g.Typed, g.Duration)
	g.Result.Difficulty = g.Difficulty.String()
	switch g.Mode {
	case Mode30Sec:
		g.Result.Mode = "30sec"
	case Mode60Sec:
		g.Result.Mode = "60sec"
	default:
		g.Result.Mode = "normal"
	}

	// Show a character-by-character diff
	fmt.Println()
	color.New(color.FgWhite, color.Bold).Println("  📝 What you typed:")
	fmt.Println()
	fmt.Print("  ")
	fmt.Println(ColorDiff(g.Target, g.Typed))

	// Show analytics
	DisplayAnalytics(g.Result)

	// Save to leaderboard
	if err := SaveResult(g.Result); err != nil {
		color.New(color.FgRed, color.Faint).Printf("  (Could not save score: %v)\n", err)
	} else {
		color.New(color.FgCyan, color.Faint).Println("  ✅ Score saved to leaderboard.")
	}

	// Terminal beep on completion
	Beep()

	PressEnterToContinue()
}
