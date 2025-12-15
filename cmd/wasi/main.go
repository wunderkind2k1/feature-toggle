package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/sven/feature-toggle/pkg/toggle"
)

var manager *toggle.Manager

func main() {
	// Initialize using FileFetcher for WASI
	// We mapped host CWD to /, so this should access features.json in project root
	path := "/features.json"

	fmt.Println("[WASI] Starting Feature Toggle Service. interactive mode.")
	fetcher := toggle.NewFileFetcher(path)
	manager = toggle.NewManager(fetcher)

	go manager.Start(2 * time.Second)

	// Allow a moment for initial fetch to complete in background
	time.Sleep(100 * time.Millisecond)

	// Interactive Loop
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if len(parts) == 0 {
			continue
		}

		cmd := parts[0]
		switch cmd {
		case "get":
			if len(parts) < 2 {
				fmt.Println("ERR: missing key")
				continue
			}
			key := parts[1]
			val := manager.Get(key)
			fmt.Printf("VALUE %s: %v\n", key, val)
		case "exit":
			return
		case "ping":
			fmt.Println("PONG")
		default:
			fmt.Println("ERR: unknown command")
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
	}
}

// Keep exports if needed for future, but main loop handles interaction now
//
//go:wasmexport malloc
func malloc(size int32) *byte {
	buf := make([]byte, size)
	return &buf[0]
}

//go:wasmexport get_feature_bool
func getFeatureBool(namePtr *byte, nameLen int32) int32 {
	// Not used in interactive mode logic
	return 0
}
