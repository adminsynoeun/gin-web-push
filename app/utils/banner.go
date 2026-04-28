package utils

import (
	"fmt"
	"time"

	"github.com/fatih/color"
)

// ── Banner ────────────────────────────────────────────────────────────────────

const banner = `
╔════════════════════════════════════════════════════════════════════════╗
║                                                                        ║
║   ██╗    ██╗███████╗██████╗     ██████╗ ██╗   ██╗███████╗██╗  ██╗    ║
║   ██║    ██║██╔════╝██╔══██╗    ██╔══██╗██║   ██║██╔════╝██║  ██║    ║
║   ██║ █╗ ██║█████╗  ██████╔╝    ██████╔╝██║   ██║███████╗███████║    ║
║   ██║███╗██║██╔══╝  ██╔══██╗    ██╔═══╝ ██║   ██║╚════██╗██╔══██║    ║
║   ╚███╔███╔╝███████╗██████╔╝    ██║     ╚██████╔╝███████║██║  ██║    ║
║    ╚══╝╚══╝ ╚══════╝╚═════╝     ╚═╝      ╚═════╝ ╚══════╝╚═╝  ╚═╝    ║
║                                                                        ║
║           W E B   P U S H   E V E N T   A P I                         ║
║                                                                        ║
╠════════════════════════════════════════════════════════════════════════╣
║  ◈  System   │  Web Push Event Processing Service                      ║
║  ◈  Engine   │  Go / Gin Framework                                     ║
║  ◈  Protocol │  HTTP  (REST)                                           ║
║  ◈  Status   │  Initializing...                                        ║
╚════════════════════════════════════════════════════════════════════════╝`

// PrintStartupBanner prints the colorful ASCII banner to stdout.
func PrintStartupBanner() {
	color.Cyan(banner)
	fmt.Println()
}

// ── Colour palette ────────────────────────────────────────────────────────────

var (
	cCyan   = color.New(color.FgCyan, color.Bold)
	cGreen  = color.New(color.FgGreen, color.Bold)
	cYellow = color.New(color.FgYellow, color.Bold)
	cRed    = color.New(color.FgRed, color.Bold)
	cWhite  = color.New(color.FgWhite)
	cBold   = color.New(color.FgHiWhite, color.Bold)
	cDim    = color.New(color.FgHiBlack)
)

// ── Startup log helpers ───────────────────────────────────────────────────────

// LogStep prints a pending step:  cyan ◈  [label]  msg
func LogStep(label, msg string) {
	cCyan.Print("  ◈  ")
	cBold.Printf("%-14s", label)
	cWhite.Printf("  %s\n", msg)
}

// LogOK prints a success line:  green ✔  [label]  msg
func LogOK(label, msg string) {
	cGreen.Print("  ✔  ")
	cBold.Printf("%-14s", label)
	cWhite.Printf("  %s\n", msg)
}

// LogWarn prints a warning line:  yellow ⚠  [label]  msg
func LogWarn(label, msg string) {
	cYellow.Print("  ⚠  ")
	cBold.Printf("%-14s", label)
	cYellow.Printf("  %s\n", msg)
}

// LogFail prints a failure line:  red ✘  [label]  msg
func LogFail(label, msg string) {
	cRed.Print("  ✘  ")
	cBold.Printf("%-14s", label)
	cRed.Printf("  %s\n", msg)
}

// LogInfo prints an info line:  yellow ➤  [label]  msg
func LogInfo(label, msg string) {
	cYellow.Print("  ➤  ")
	cBold.Printf("%-14s", label)
	cWhite.Printf("  %s\n", msg)
}

// LogDivider prints a subtle separator line.
func LogDivider() {
	cDim.Println("  ─────────────────────────────────────────────────────")
}

// LogReady prints the final "server ready" line.
func LogReady(addr string) {
	fmt.Println()
	cGreen.Printf("  ✦  Server ready  →  %s\n", addr)
	cDim.Printf("  ⏱  %s\n", time.Now().Format("2006-01-02  15:04:05  MST"))
	fmt.Println()
}

// LogShutdown prints the shutdown notice.
func LogShutdown() {
	fmt.Println()
	cRed.Println("  ⛔  Shutdown signal received — draining connections...")
	fmt.Println()
}

// LogStopped prints the clean-stop confirmation.
func LogStopped(err error) {
	if err != nil {
		cRed.Printf("  ✘  Graceful shutdown failed: %v\n\n", err)
	} else {
		cGreen.Println("  ✔  Server stopped cleanly")
		fmt.Println()
	}
}
