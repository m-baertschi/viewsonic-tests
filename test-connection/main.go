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

	fmt.Println("Waiting for connection (timeout 30s)...")

	timeout := time.After(30 * time.Second)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-timeout:
			// Try one last time or just fail
			_, err := client.GetPower()
			if err != nil {
				fmt.Println("Unable to connect")
				os.Exit(1)
			} else {
				fmt.Println("Connection OK")
				os.Exit(0)
			}
		case <-ticker.C:
			_, err := client.GetPower()
			if err == nil {
				fmt.Println("Connection OK")
				os.Exit(0)
			}
		}
	}
}
