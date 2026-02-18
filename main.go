// TypeMaster — A production-ready CLI Typing Master application in Go.
//
// Run `typemaster` after installing to start the game.
//
// Project structure:
//   main.go       — Entry point, main menu
//   game.go       — Game session orchestration
//   difficulty.go — Difficulty levels and prompt banks
//   analytics.go  — WPM/CPM/Accuracy calculations and leaderboard
//   utils.go      — Raw terminal input, ASCII banner, helpers
package main

import (
	"fmt"
	"os"

	"github.com/fatih/color"
)

// currentDifficulty tracks the globally selected difficulty across menu visits
var currentDifficulty = Medium

// currentMode tracks the currently selected game mode
var currentMode = ModeNormal

func main() {
	// Seed random (Go 1.20+ auto-seeds, but explicit is fine for older versions)
	ClearScreen()
	PrintASCIIBanner()
	mainMenu()
}

// mainMenu displays and handles the main navigation loop
func mainMenu() {
	for {
		printMainMenu()
		choice := readMenuChoice(6)

		switch choice {
		case 1: // Start Game
			session := NewGameSession(currentDifficulty, currentMode)
			session.Run()
			ClearScreen()
			PrintASCIIBanner()

		case 2: // Change Difficulty
			changeDifficulty()

		case 3: // Change Mode
			changeMode()

		case 4: // View Leaderboard
			ClearScreen()
			PrintASCIIBanner()
			DisplayLeaderboard()
			PressEnterToContinue()
			ClearScreen()
			PrintASCIIBanner()

		case 5: // How to Install
			showInstallGuide()

		case 6: // Exit
			color.New(color.FgCyan, color.Bold).Println("\n  Thanks for playing TypeMaster! Happy typing! ⌨️\n")
			os.Exit(0)
		}
	}
}

// printMainMenu renders the main menu UI
func printMainMenu() {
	cyan := color.New(color.FgCyan, color.Bold)
	green := color.New(color.FgGreen, color.Bold)
	yellow := color.New(color.FgYellow)
	white := color.New(color.FgWhite)
	faint := color.New(color.FgWhite, color.Faint)

	cyan.Println("  ╔══════════════════════════════════════════╗")
	cyan.Println("  ║              MAIN MENU                   ║")
	cyan.Println("  ╚══════════════════════════════════════════╝")
	fmt.Println()

	green.Println("  [1]  🎮  Start Game")
	white.Println("  [2]  ⚙️   Change Difficulty")
	white.Println("  [3]  ⏱️   Change Mode")
	white.Println("  [4]  🏆  View Leaderboard")
	white.Println("  [5]  📦  Installation Guide")
	white.Println("  [6]  🚪  Exit")
	fmt.Println()

	yellow.Printf("  Current Difficulty : %s\n", currentDifficulty.String())
	modeStr := "Classic (no time limit)"
	switch currentMode {
	case Mode30Sec:
		modeStr = "⏱ 30-Second Sprint"
	case Mode60Sec:
		modeStr = "⏱ 60-Second Marathon"
	}
	yellow.Printf("  Current Mode       : %s\n", modeStr)
	fmt.Println()
	faint.Print("  Enter choice [1-6]: ")
}

// changeDifficulty shows the difficulty submenu and updates the global setting
func changeDifficulty() {
	ClearScreen()
	PrintASCIIBanner()

	cyan := color.New(color.FgCyan, color.Bold)
	white := color.New(color.FgWhite)
	faint := color.New(color.FgWhite, color.Faint)

	cyan.Println("  ╔══════════════════════════════════════════╗")
	cyan.Println("  ║           SELECT DIFFICULTY               ║")
	cyan.Println("  ╚══════════════════════════════════════════╝")
	fmt.Println()

	white.Println("  [1]  🟢  Easy    — Simple short words (3-5 letters)")
	white.Println("  [2]  🟡  Medium  — Longer words and simple sentences")
	white.Println("  [3]  🔴  Hard    — Complex text with punctuation & numbers")
	fmt.Println()
	faint.Print("  Enter choice [1-3]: ")

	choice := readMenuChoice(3)
	switch choice {
	case 1:
		currentDifficulty = Easy
	case 2:
		currentDifficulty = Medium
	case 3:
		currentDifficulty = Hard
	}

	color.New(color.FgGreen, color.Bold).Printf("\n  ✅ Difficulty set to: %s\n", currentDifficulty.String())
	PressEnterToContinue()
	ClearScreen()
	PrintASCIIBanner()
}

// changeMode shows the game mode submenu and updates the global setting
func changeMode() {
	ClearScreen()
	PrintASCIIBanner()

	cyan := color.New(color.FgCyan, color.Bold)
	white := color.New(color.FgWhite)
	faint := color.New(color.FgWhite, color.Faint)

	cyan.Println("  ╔══════════════════════════════════════════╗")
	cyan.Println("  ║             SELECT GAME MODE              ║")
	cyan.Println("  ╚══════════════════════════════════════════╝")
	fmt.Println()

	white.Println("  [1]  🏁  Classic       — Finish the full text at your own pace")
	white.Println("  [2]  ⏱️   30-Sec Sprint  — Type as much as you can in 30 seconds")
	white.Println("  [3]  ⏱️   60-Sec Marathon— Type as much as you can in 60 seconds")
	fmt.Println()
	faint.Print("  Enter choice [1-3]: ")

	choice := readMenuChoice(3)
	switch choice {
	case 1:
		currentMode = ModeNormal
	case 2:
		currentMode = Mode30Sec
	case 3:
		currentMode = Mode60Sec
	}

	color.New(color.FgGreen, color.Bold).Println("\n  ✅ Mode updated!")
	PressEnterToContinue()
	ClearScreen()
	PrintASCIIBanner()
}

// showInstallGuide prints platform-specific installation instructions
func showInstallGuide() {
	ClearScreen()
	PrintASCIIBanner()

	cyan := color.New(color.FgCyan, color.Bold)
	yellow := color.New(color.FgYellow, color.Bold)
	white := color.New(color.FgWhite)
	green := color.New(color.FgGreen)

	cyan.Println("  ╔══════════════════════════════════════════════════╗")
	cyan.Println("  ║              📦  INSTALLATION GUIDE               ║")
	cyan.Println("  ╚══════════════════════════════════════════════════╝")
	fmt.Println()

	yellow.Println("  ── Prerequisites ─────────────────────────────────")
	white.Println("  Install Go from: https://golang.org/dl/")
	white.Println("  Verify: go version")
	fmt.Println()

	yellow.Println("  ── Build & Install ────────────────────────────────")
	fmt.Println()

	green.Println("  Linux / macOS:")
	white.Println("    git clone https://github.com/yourname/typemaster")
	white.Println("    cd typemaster")
	white.Println("    go mod tidy")
	white.Println("    go build -o typemaster .")
	white.Println("    sudo mv typemaster /usr/local/bin/")
	white.Println("    typemaster   # run from anywhere!")
	fmt.Println()

	green.Println("  Windows (PowerShell):")
	white.Println("    git clone https://github.com/yourname/typemaster")
	white.Println("    cd typemaster")
	white.Println("    go mod tidy")
	white.Println("    go build -o typemaster.exe .")
	white.Println("    # Move typemaster.exe to a folder in your PATH")
	white.Println("    # e.g. C:\\Users\\YourName\\bin\\")
	white.Println("    typemaster   # run from anywhere!")
	fmt.Println()

	yellow.Println("  ── Uninstall ───────────────────────────────────────")
	white.Println("  Linux/macOS : sudo rm /usr/local/bin/typemaster")
	white.Println("  Windows     : Delete typemaster.exe from PATH folder")
	white.Println("  Data files  : rm -rf ~/.typemaster")
	fmt.Println()

	yellow.Println("  ── Leaderboard Location ────────────────────────────")
	white.Println("  ~/.typemaster/leaderboard.json")
	fmt.Println()

	PressEnterToContinue()
	ClearScreen()
	PrintASCIIBanner()
}

// readMenuChoice reads a single integer choice from stdin (1..max)
// It keeps prompting until a valid choice is entered.
func readMenuChoice(max int) int {
	for {
		var choice int
		_, err := fmt.Scanf("%d\n", &choice)
		if err != nil {
			// Clear bad input
			fmt.Scanf("%s\n")
			color.New(color.FgRed).Printf("  ⚠  Invalid input. Enter a number between 1 and %d: ", max)
			continue
		}
		if choice < 1 || choice > max {
			color.New(color.FgRed).Printf("  ⚠  Please enter a number between 1 and %d: ", max)
			continue
		}
		return choice
	}
}
