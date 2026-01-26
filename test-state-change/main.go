package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/m-baertschi/viewsonic"
)

func main() {
	ip := flag.String("ip", "", "IP address of the projector (e.g., 192.168.41.64)")
	flag.Parse()

	if *ip == "" {
		fmt.Println("Error: Please provide an IP address using the -ip flag.")
		os.Exit(1)
	}

	// Auto-add port 4661 if not specified
	if !strings.Contains(*ip, ":") {
		*ip = *ip + ":4661"
	}

	fmt.Printf("Connecting to projector at %s...\n", *ip)
	client := viewsonic.New(*ip)
	defer client.Close()

	// Wait a brief moment for connection
	time.Sleep(1 * time.Second)

	fmt.Println("\nStarting stress test to reproduce firmware bug...")
	fmt.Println("Tracking state changes (1=ON, 0=OFF)...")

	// Get the initial state so we have a baseline to compare against
	lastState, err := client.GetPower()
	if err != nil {
		fmt.Printf("Error getting initial state: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Initial State: %v\n", lastState)
	fmt.Println("---------------------------------------------------")

	count := 0

	for {
		count++

		// Add a slight timestamp for logging
		ts := time.Now().Format("15:04:05.000")

		currentState, err := client.GetPower()

		if err != nil {
			// If an error occurs (checksum or network), log it clearly on a new line
			fmt.Printf("\n[%s] [!] Command #%d FAILED: %v\n", ts, count, err)
			// Optional: exit or continue depending on if you want to test recovery
			os.Exit(1)
		}

		// Detect State Change
		if currentState != lastState {
			// Print a permanent log line (New Line)
			fmt.Printf("\n[%s] [!] STATE CHANGE DETECTED at #%d: %v -> %v\n", ts, count, lastState, currentState)

			// If we are hunting a "phantom off" bug (1 -> 0), you might want to highlight it specifically:
			if lastState == viewsonic.PowerStateOn && currentState == viewsonic.PowerStateOff { // Assuming boolean, adjust if int
				fmt.Printf("        >>> ALERT: Projector reported OFF while running!\n")
			}

			lastState = currentState
		} else {
			// If stable, overwrite the current line so we know it's working but don't spam the logs
			fmt.Printf("\r[%s] Command #%d: Stable (State: %v)   ", ts, count, currentState)
		}

		// Sleep 100ms
		time.Sleep(100 * time.Millisecond)
	}
}
