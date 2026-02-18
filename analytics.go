package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/fatih/color"
)

// GameResult holds the results of a completed typing session
type GameResult struct {
	Timestamp    time.Time  `json:"timestamp"`
	Difficulty   string     `json:"difficulty"`
	WPM          float64    `json:"wpm"`
	CPM          float64    `json:"cpm"`
	Accuracy     float64    `json:"accuracy"`
	TimeTaken    float64    `json:"time_taken_seconds"`
	TotalChars   int        `json:"total_chars"`
	MistypedChars int       `json:"mistyped_chars"`
	Mode         string     `json:"mode"` // "timed" or "normal"
}

// CalculateAnalytics computes all typing metrics from a completed session
func CalculateAnalytics(target, typed string, duration time.Duration) GameResult {
	totalChars := len(typed)
	mistypedChars := countMistypes(target, typed)
	correctChars := totalChars - mistypedChars

	seconds := duration.Seconds()
	if seconds <= 0 {
		seconds = 0.01 // prevent division by zero
	}

	minutes := seconds / 60.0

	// CPM = correct characters per minute
	cpm := float64(correctChars) / minutes

	// WPM = CPM / 5 (standard: 1 word = 5 characters)
	wpm := cpm / 5.0

	// Accuracy = correct chars / total typed chars * 100
	accuracy := 100.0
	if totalChars > 0 {
		accuracy = (float64(correctChars) / float64(totalChars)) * 100.0
	}

	// Round to 2 decimal places
	wpm = math.Round(wpm*100) / 100
	cpm = math.Round(cpm*100) / 100
	accuracy = math.Round(accuracy*100) / 100

	return GameResult{
		Timestamp:     time.Now(),
		WPM:           wpm,
		CPM:           cpm,
		Accuracy:      accuracy,
		TimeTaken:     math.Round(seconds*100) / 100,
		TotalChars:    totalChars,
		MistypedChars: mistypedChars,
	}
}

// countMistypes counts how many characters don't match between target and typed
func countMistypes(target, typed string) int {
	mistypes := 0
	targetRunes := []rune(target)
	typedRunes := []rune(typed)

	// Count characters typed beyond target length as mistakes
	if len(typedRunes) > len(targetRunes) {
		mistypes += len(typedRunes) - len(targetRunes)
		typedRunes = typedRunes[:len(targetRunes)]
	}

	for i := 0; i < len(typedRunes); i++ {
		if typedRunes[i] != targetRunes[i] {
			mistypes++
		}
	}
	return mistypes
}

// DisplayAnalytics prints a beautiful analytics report after a game
func DisplayAnalytics(result GameResult) {
	yellow := color.New(color.FgYellow, color.Bold)
	green := color.New(color.FgGreen, color.Bold)
	red := color.New(color.FgRed, color.Bold)
	cyan := color.New(color.FgCyan, color.Bold)
	white := color.New(color.FgWhite, color.Bold)

	fmt.Println()
	cyan.Println("╔══════════════════════════════════════════╗")
	cyan.Println("║           📊  YOUR RESULTS               ║")
	cyan.Println("╚══════════════════════════════════════════╝")
	fmt.Println()

	white.Printf("  %-22s ", "⏱  Time Taken:")
	yellow.Printf("%.2f seconds\n", result.TimeTaken)

	white.Printf("  %-22s ", "🚀  WPM:")
	if result.WPM >= 60 {
		green.Printf("%.2f\n", result.WPM)
	} else if result.WPM >= 30 {
		yellow.Printf("%.2f\n", result.WPM)
	} else {
		red.Printf("%.2f\n", result.WPM)
	}

	white.Printf("  %-22s ", "⌨️  CPM:")
	yellow.Printf("%.2f\n", result.CPM)

	white.Printf("  %-22s ", "🎯  Accuracy:")
	if result.Accuracy >= 95 {
		green.Printf("%.2f%%\n", result.Accuracy)
	} else if result.Accuracy >= 80 {
		yellow.Printf("%.2f%%\n", result.Accuracy)
	} else {
		red.Printf("%.2f%%\n", result.Accuracy)
	}

	white.Printf("  %-22s ", "✅  Correct Chars:")
	green.Printf("%d\n", result.TotalChars-result.MistypedChars)

	white.Printf("  %-22s ", "❌  Mistyped Chars:")
	if result.MistypedChars == 0 {
		green.Printf("%d (Perfect!)\n", result.MistypedChars)
	} else {
		red.Printf("%d\n", result.MistypedChars)
	}

	fmt.Println()

	// Performance badge
	switch {
	case result.WPM >= 80 && result.Accuracy >= 95:
		green.Println("  🏆  LEGENDARY TYPIST! Absolutely incredible performance!")
	case result.WPM >= 60 && result.Accuracy >= 90:
		green.Println("  🥇  EXPERT TYPIST! Outstanding work!")
	case result.WPM >= 40 && result.Accuracy >= 85:
		yellow.Println("  🥈  INTERMEDIATE TYPIST! Keep practicing!")
	case result.WPM >= 20:
		yellow.Println("  🥉  BEGINNER TYPIST! You're improving!")
	default:
		red.Println("  💪  KEEP GOING! Practice makes perfect!")
	}
	fmt.Println()
}

// ColorDiff renders target text with per-character color coding against typed input
func ColorDiff(target, typed string) string {
	targetRunes := []rune(target)
	typedRunes := []rune(typed)
	var sb strings.Builder

	green := color.New(color.FgGreen).SprintFunc()
	red := color.New(color.FgRed, color.Underline).SprintFunc()
	white := color.New(color.FgWhite, color.Faint).SprintFunc()

	for i, ch := range targetRunes {
		if i < len(typedRunes) {
			if typedRunes[i] == ch {
				sb.WriteString(green(string(ch)))
			} else {
				// Show what the user typed instead, underlined in red
				sb.WriteString(red(string(typedRunes[i])))
			}
		} else {
			// Not yet typed — show dimmed
			sb.WriteString(white(string(ch)))
		}
	}

	// Show extra characters typed beyond target
	if len(typedRunes) > len(targetRunes) {
		extra := color.New(color.FgRed, color.Bold).SprintFunc()
		for i := len(targetRunes); i < len(typedRunes); i++ {
			sb.WriteString(extra(string(typedRunes[i])))
		}
	}

	return sb.String()
}

// ============================================================
// LEADERBOARD (stored in ~/.typemaster/leaderboard.json)
// ============================================================

// getLeaderboardPath returns the path to the leaderboard JSON file
func getLeaderboardPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "leaderboard.json"
	}
	dir := filepath.Join(home, ".typemaster")
	_ = os.MkdirAll(dir, 0755)
	return filepath.Join(dir, "leaderboard.json")
}

// SaveResult appends a game result to the local leaderboard JSON file
func SaveResult(result GameResult) error {
	path := getLeaderboardPath()

	existing := LoadLeaderboard()
	existing = append(existing, result)

	// Keep only top 100 results
	sort.Slice(existing, func(i, j int) bool {
		return existing[i].WPM > existing[j].WPM
	})
	if len(existing) > 100 {
		existing = existing[:100]
	}

	data, err := json.MarshalIndent(existing, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadLeaderboard reads all results from the leaderboard JSON file
func LoadLeaderboard() []GameResult {
	path := getLeaderboardPath()
	data, err := os.ReadFile(path)
	if err != nil {
		return []GameResult{}
	}
	var results []GameResult
	_ = json.Unmarshal(data, &results)
	return results
}

// DisplayLeaderboard prints the top 10 scores from the leaderboard
func DisplayLeaderboard() {
	results := LoadLeaderboard()
	cyan := color.New(color.FgCyan, color.Bold)
	yellow := color.New(color.FgYellow)
	green := color.New(color.FgGreen, color.Bold)
	white := color.New(color.FgWhite)

	fmt.Println()
	cyan.Println("╔══════════════════════════════════════════════════════════╗")
	cyan.Println("║                  🏆  LEADERBOARD (Top 10)               ║")
	cyan.Println("╠══════════════════════════════════════════════════════════╣")
	cyan.Println("║  #   WPM     Accuracy   Difficulty   Date               ║")
	cyan.Println("╠══════════════════════════════════════════════════════════╣")

	if len(results) == 0 {
		cyan.Println("║          No scores yet — play a game first!              ║")
	} else {
		limit := 10
		if len(results) < limit {
			limit = len(results)
		}
		for i := 0; i < limit; i++ {
			r := results[i]
			rank := fmt.Sprintf("%d", i+1)
			wpm := fmt.Sprintf("%.1f", r.WPM)
			acc := fmt.Sprintf("%.1f%%", r.Accuracy)
			date := r.Timestamp.Format("Jan 02 2006")
			line := fmt.Sprintf("║  %-3s %-7s %-10s %-12s %-18s ║", rank, wpm, acc, r.Difficulty, date)
			if i == 0 {
				green.Println(line)
			} else if i < 3 {
				yellow.Println(line)
			} else {
				white.Println(line)
			}
		}
	}

	cyan.Println("╚══════════════════════════════════════════════════════════╝")
	fmt.Println()
}
