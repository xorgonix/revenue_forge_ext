// Package pocketflow is a minimalist workflow orchestration framework for Go.
//
// It is a port of the Python PocketFlow library, providing the same core
// functionality with idiomatic Go patterns.
//
// # Core Concepts
//
// Nodes are the building blocks of workflows. Each node has three lifecycle phases:
//   - Prep: Prepare data from shared state
//   - Exec: Execute the main logic
//   - Post: Post-process and determine the next action
//
// Flows orchestrate the execution of connected nodes based on action strings
// returned from Post methods.
//
// # Node Chaining
//
// Instead of Python's >> operator, Go uses method chaining:
//
//	// Python: node_a >> node_b >> node_c
//	nodeA.Then(nodeB).Then(nodeC)
//
//	// Python: node_a - "error" >> error_handler
//	nodeA.On("error").Then(errorHandler)
//
// # Basic Usage
//
//	// Create nodes
//	node1 := pocketflow.NewFuncNode(func(prepRes any) (any, error) {
//	    return "processed", nil
//	})
//
//	node2 := pocketflow.NewFuncNode(func(prepRes any) (any, error) {
//	    return "done", nil
//	})
//
//	// Chain nodes
//	node1.Then(node2)
//
//	// Create and run flow
//	flow := pocketflow.NewFlow(node1)
//	shared := pocketflow.Shared{"data": "input"}
//	action, err := flow.Run(shared)
//
// # Async Support
//
// For concurrent execution, use AsyncNode and AsyncFlow with context:
//
//	node := pocketflow.NewAsyncNode()
//	node.ExecFunc = func(ctx context.Context, prepRes any) (any, error) {
//	    // async work here
//	    return result, nil
//	}
//
//	flow := pocketflow.NewAsyncFlow(node)
//	ctx := context.Background()
//	action, err := flow.RunAsync(ctx, shared)
//
// # Retry Support
//
// Nodes support automatic retry with configurable attempts and wait time:
//
//	node := pocketflow.NewRetryNode(
//	    pocketflow.WithMaxRetries(3),
//	    pocketflow.WithWait(time.Second),
//	)
package pocketflow

// Version is the current version of PocketFlowGo
const Version = "0.1.0"
