// Example: Parallel batch processing with AsyncParallelBatchNode
package main

import (
	"context"
	"fmt"
	"time"

	pf "github.com/lalolv/PocketFlowGo"
)

func main() {
	// Create a parallel batch node
	node := pf.NewAsyncParallelBatchNode()

	node.PrepFunc = func(ctx context.Context, shared pf.Shared) (any, error) {
		// Return a list of items to process in parallel
		urls := shared["urls"].([]string)
		items := make([]any, len(urls))
		for i, url := range urls {
			items[i] = url
		}
		return items, nil
	}

	node.ExecFunc = func(ctx context.Context, prepRes any) (any, error) {
		url := prepRes.(string)
		fmt.Printf("[%s] Fetching %s...\n", time.Now().Format("15:04:05.000"), url)

		// Simulate network request
		time.Sleep(500 * time.Millisecond)

		result := fmt.Sprintf("data from %s", url)
		fmt.Printf("[%s] Completed %s\n", time.Now().Format("15:04:05.000"), url)
		return result, nil
	}

	node.PostFunc = func(ctx context.Context, shared pf.Shared, prepRes, execRes any) (string, error) {
		results := execRes.([]any)
		shared["results"] = results
		return "", nil
	}

	// Create async flow
	flow := pf.NewAsyncFlow(node)

	// Prepare test data
	shared := pf.Shared{
		"urls": []string{
			"https://api1.example.com",
			"https://api2.example.com",
			"https://api3.example.com",
			"https://api4.example.com",
			"https://api5.example.com",
		},
	}

	// Run with context (supports cancellation)
	ctx := context.Background()
	start := time.Now()

	fmt.Println("Starting parallel fetch...")
	_, err := flow.RunAsync(ctx, shared)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	elapsed := time.Since(start)
	fmt.Printf("\nAll requests completed in %v\n", elapsed)
	fmt.Printf("Results: %v\n", shared["results"])
	fmt.Println("\nNote: With 5 requests @ 500ms each, sequential would take ~2.5s")
	fmt.Println("Parallel execution completed much faster!")
}
