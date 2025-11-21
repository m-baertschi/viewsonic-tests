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

	// Assume connection works or wait a brief moment for the background dialer
	time.Sleep(1 * time.Second)

	fmt.Println("\nStarting stress test to reproduce firmware bug...")
	fmt.Println("Looping GetPower() command until failure...")
	fmt.Println("We expect 1 in 50 commands to fail")

	count := 0
	for {
		count++
		state, err := client.GetPower()

		if err != nil {
			fmt.Printf("\n[!] Command #%d FAILED!\n", count)
			fmt.Printf("Error: %v\n", err)
			os.Exit(1)
		} else {
			fmt.Printf("\rCommand #%d: OK (State: %v (1=on;0=off))   ", count, state)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
