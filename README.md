# ⌨️ TypeMaster — CLI Typing Master in Go

> Train Your Fingers. Master the Keys.

A production-ready, fully terminal-based typing speed trainer written in Go. Works on Linux, macOS, and Windows.

---

## ✨ Features

| Feature | Details |
|---|---|
| 🎮 Game Modes | Classic, 30-Second Sprint, 60-Second Marathon |
| 🎯 Difficulty | Easy / Medium / Hard (with curated prompt banks) |
| 📊 Analytics | WPM, CPM, Accuracy %, Time Taken, Mistyped Chars |
| 🎨 Color Coding | Green = correct, Red = wrong, Yellow = stats |
| ⌨️ Real-time Input | No Enter needed per character — raw terminal mode |
| 🏆 Leaderboard | Top 10 scores saved locally to `~/.typemaster/leaderboard.json` |
| 🖥️ Cross-platform | Linux, macOS, Windows (VS Code terminal, native terminal) |
| 🔔 Audio Cue | Terminal bell on session completion |
| 🎨 ASCII Art | Stunning banner at startup |

---

## 📁 Project Structure

```
typemaster/
├── main.go         # Entry point + main menu + navigation
├── game.go         # Game session orchestration
├── difficulty.go   # Difficulty levels + prompt text banks
├── analytics.go    # WPM/CPM/Accuracy math + leaderboard + color diff
├── utils.go        # Raw terminal input, ASCII art, helpers
├── go.mod          # Go module definition
├── go.sum          # Dependency checksums
└── README.md       # This file
```

---

## 🚀 Quick Start

### Prerequisites

Install Go from: https://golang.org/dl/ (version 1.21+ recommended)

Verify installation:
```bash
go version
# go version go1.21.x ...
```

### 1. Clone the Repository

```bash
git clone https://github.com/yourname/typemaster
cd typemaster
```

### 2. Download Dependencies

```bash
go mod tidy
```

### 3. Build & Install

---

#### 🐧 Linux

```bash
# Build
go build -o typemaster .

# Install globally
sudo mv typemaster /usr/local/bin/

# Run from anywhere
typemaster
```

---

#### 🍎 macOS

```bash
# Build
go build -o typemaster .

# Install globally (Homebrew prefix works too)
sudo mv typemaster /usr/local/bin/

# Run from anywhere
typemaster
```

If you get a security warning, run:
```bash
sudo xattr -d com.apple.quarantine /usr/local/bin/typemaster
```

---

#### 🪟 Windows (PowerShell)

```powershell
# Build
go build -o typemaster.exe .

# Option A: Move to existing PATH folder
Move-Item typemaster.exe "C:\Windows\System32\"

# Option B: Create a personal bin folder and add to PATH
New-Item -ItemType Directory -Path "$env:USERPROFILE\bin" -Force
Move-Item typemaster.exe "$env:USERPROFILE\bin\"
[System.Environment]::SetEnvironmentVariable("PATH", $env:PATH + ";$env:USERPROFILE\bin", "User")

# Restart PowerShell, then run:
typemaster
```

---

## 🎮 How to Play

```
typemaster
```

### Main Menu

```
  [1]  🎮  Start Game
  [2]  ⚙️   Change Difficulty
  [3]  ⏱️   Change Mode
  [4]  🏆  View Leaderboard
  [5]  📦  Installation Guide
  [6]  🚪  Exit
```

### Controls During Typing

| Key | Action |
|---|---|
| Any character | Types that character |
| Backspace | Deletes last character |
| Enter | Submits your answer |
| Escape / Ctrl+C | Cancels the session |

### Color Coding

- 🟢 **Green** — Correct character
- 🔴 **Red** — Wrong character (underlined)
- ⬜ **Dim white** — Not yet typed

---

## 📊 Analytics Explained

| Metric | Formula |
|---|---|
| **WPM** | (Correct chars / 5) / minutes |
| **CPM** | Correct chars / minutes |
| **Accuracy** | (Correct chars / Total typed) × 100 |
| **Mistyped** | Characters that don't match target |

### Performance Badges

| Badge | Requirement |
|---|---|
| 🏆 LEGENDARY | WPM ≥ 80 AND Accuracy ≥ 95% |
| 🥇 EXPERT | WPM ≥ 60 AND Accuracy ≥ 90% |
| 🥈 INTERMEDIATE | WPM ≥ 40 AND Accuracy ≥ 85% |
| 🥉 BEGINNER | WPM ≥ 20 |
| 💪 KEEP GOING | Below beginner |

---

## 🏆 Leaderboard

Scores are automatically saved after every game to:

```
~/.typemaster/leaderboard.json   # Linux / macOS
C:\Users\<name>\.typemaster\leaderboard.json  # Windows
```

Top 100 scores are retained (ranked by WPM). View them from the main menu.

---

## 🗑️ Uninstall

```bash
# Linux / macOS
sudo rm /usr/local/bin/typemaster
rm -rf ~/.typemaster          # removes leaderboard data

# Windows
Remove-Item "C:\Windows\System32\typemaster.exe"
Remove-Item -Recurse "$env:USERPROFILE\.typemaster"
```

---

## 🛠️ Development

```bash
# Run without building
go run .

# Build with version info
go build -ldflags="-X main.version=1.0.0" -o typemaster .

# Cross-compile
GOOS=linux GOARCH=amd64 go build -o typemaster-linux .
GOOS=darwin GOARCH=arm64 go build -o typemaster-mac-arm .
GOOS=windows GOARCH=amd64 go build -o typemaster.exe .
```

---

## 📦 Dependencies

| Package | Purpose |
|---|---|
| `github.com/fatih/color` | Colored terminal output |
| `golang.org/x/term` | Raw terminal mode (real-time keystroke capture) |

Both are minimal, well-maintained, production-grade libraries.

---

## 📜 License

MIT License — free to use, modify, and distribute.

---

*Built with ❤️ and Go.*
