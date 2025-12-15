//go:build js && wasm

package main

import (
	"fmt"
	"syscall/js"
	"time"

	"github.com/sven/feature-toggle/pkg/toggle"
)

var manager *toggle.Manager

func main() {
	c := make(chan struct{})

	// Initialize the manager
	// We'll assume the features.json is at the root relative to the page
	fetcher := toggle.NewHTTPFetcher("http://localhost:8085/features.json")
	manager = toggle.NewManager(fetcher)

	// Expose functions to JS
	js.Global().Set("featureToggle", js.ValueOf(map[string]interface{}{
		"start": js.FuncOf(start),
		"get":   js.FuncOf(get),
	}))

	fmt.Println("Feature Toggle WASM initialized")
	<-c
}

func start(this js.Value, args []js.Value) interface{} {
	interval := 5 * time.Second
	if len(args) > 0 && args[0].Type() == js.TypeNumber {
		interval = time.Duration(args[0].Int()) * time.Millisecond
	}

	fmt.Printf("Starting manager with interval: %v\n", interval)
	go manager.Start(interval)
	return nil
}

func get(this js.Value, args []js.Value) interface{} {
	if len(args) == 0 {
		return nil
	}
	key := args[0].String()
	val := manager.Get(key)
	return js.ValueOf(val)
}
