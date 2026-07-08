// Example: Basic node chaining and flow execution
package main

import (
	"fmt"

	pf "github.com/lalolv/PocketFlowGo"
)

func main() {
	// Create nodes using FuncNode for simple inline logic
	node1 := pf.NewFuncNodeFull(
		// Prep: read from shared state
		func(shared pf.Shared) (any, error) {
			data := shared["input"]
			fmt.Printf("Node1 Prep: received %v\n", data)
			return data, nil
		},
		// Exec: process the data
		func(prepRes any) (any, error) {
			result := fmt.Sprintf("processed(%v)", prepRes)
			fmt.Printf("Node1 Exec: %s\n", result)
			return result, nil
		},
		// Post: store result and return action
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			shared["step1_result"] = execRes
			fmt.Printf("Node1 Post: stored result\n")
			return "default", nil // continue to next node
		},
	)

	node2 := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			prev := shared["step1_result"]
			fmt.Printf("Node2 Prep: got previous result %v\n", prev)
			return prev, nil
		},
		func(prepRes any) (any, error) {
			result := fmt.Sprintf("finalized(%v)", prepRes)
			fmt.Printf("Node2 Exec: %s\n", result)
			return result, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			shared["final_result"] = execRes
			fmt.Println("Node2 Post: done!")
			return "", nil
		},
	)

	// Chain nodes: equivalent to Python's node1 >> node2
	node1.Then(node2)

	// Create flow starting from node1
	flow := pf.NewFlow(node1)

	// Run with shared state
	shared := pf.Shared{"input": "hello world"}
	action, err := flow.Run(shared)

	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("\nFlow completed with action: '%s'\n", action)
	fmt.Printf("Final result: %v\n", shared["final_result"])
}
