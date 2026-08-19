package utils

import (
	"fmt"
	"time"
)

// LogInfo prints a message if verbose mode is enabled
func LogInfo(msg string, verbose bool) {
	if verbose {
		timestamp := time.Now().Format("15:04:05")
		fmt.Printf("[%s] INFO: %s\n", timestamp, msg)
	}
}
