// Example: Retry mechanism with fallback
package main

import (
	"errors"
	"fmt"
	"time"

	pf "github.com/lalolv/PocketFlowGo"
)

func main() {
	attemptCount := 0

	// Create a node with retry configuration
	node := pf.NewRetryNode(
		pf.WithMaxRetries(3),
		pf.WithWait(500*time.Millisecond),
	)

	node.PrepFunc = func(shared pf.Shared) (any, error) {
		return shared["url"], nil
	}

	node.ExecFunc = func(prepRes any) (any, error) {
		attemptCount++
		url := prepRes.(string)
		fmt.Printf("Attempt %d: fetching %s...\n", attemptCount, url)

		// Simulate failure for first 2 attempts
		if attemptCount < 3 {
			return nil, errors.New("connection timeout")
		}
		return "response data", nil
	}

	node.ExecFallbackFunc = func(prepRes any, err error) (any, error) {
		fmt.Printf("All retries failed, using fallback for: %v\n", prepRes)
		return "fallback data", nil
	}

	node.PostFunc = func(shared pf.Shared, prepRes, execRes any) (string, error) {
		shared["result"] = execRes
		return "", nil
	}

	// Create flow
	flow := pf.NewFlow(node)

	// Run
	shared := pf.Shared{"url": "https://api.example.com/data"}
	_, err := flow.Run(shared)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\nResult: %v\n", shared["result"])
	fmt.Printf("Total attempts: %d\n", attemptCount)
}
