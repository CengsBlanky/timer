package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

const timeFormat = "2006-01-02 15:04:05"

func main() {
	startTime := time.Now()
	fmt.Printf("Start time:   %s\n", startTime.Format(timeFormat))

	// Save original terminal state
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: terminal not available: %v\n", err)
		return
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Channel to signal exit
	done := make(chan bool, 1)

	// Handle Ctrl-C
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Handle 'q' key press in goroutine
	go func() {
		var buf [1]byte
		for {
			_, err := os.Stdin.Read(buf[:])
			if err != nil {
				return
			}
			if buf[0] == 3 {
				sigChan <- syscall.SIGINT
				return
			}
			if buf[0] == 'q' || buf[0] == 'Q' {
				done <- true
				return
			}
		}
	}()

	// Wait for exit signal
	select {
	case <-sigChan:
	case <-done:
	}

	// Print end time and duration
	endTime := time.Now()
	duration := endTime.Sub(startTime)
	fmt.Printf("\rCurrent time: %s\r\n", endTime.Format(timeFormat))
	fmt.Printf("Duration:     %s\r\n", duration.Round(time.Millisecond))
}
