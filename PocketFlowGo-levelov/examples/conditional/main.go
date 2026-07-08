// Example: Conditional routing based on actions
package main

import (
	"fmt"

	pf "github.com/lalolv/PocketFlowGo"
)

func main() {
	// Validator node - checks if value is valid
	validator := pf.NewFuncNodeFull(
		func(shared pf.Shared) (any, error) {
			return shared["value"], nil
		},
		func(prepRes any) (any, error) {
			value := prepRes.(int)
			fmt.Printf("Validating value: %d\n", value)
			return value, nil
		},
		func(shared pf.Shared, prepRes, execRes any) (string, error) {
			value := execRes.(int)
			if value > 100 {
				return "too_high", nil
			}
			if value < 0 {
				return "too_low", nil
			}
			return "valid", nil
		},
	)

	// Success handler
	successNode := pf.NewFuncNode(func(prepRes any) (any, error) {
		fmt.Println("Value is valid! Processing...")
		return "success", nil
	})

	// Error handlers
	tooHighNode := pf.NewFuncNode(func(prepRes any) (any, error) {
		fmt.Println("Error: Value too high! Must be <= 100")
		return "error", nil
	})

	tooLowNode := pf.NewFuncNode(func(prepRes any) (any, error) {
		fmt.Println("Error: Value too low! Must be >= 0")
		return "error", nil
	})

	// Set up conditional routing
	// Equivalent to Python:
	//   validator - "valid" >> success_node
	//   validator - "too_high" >> too_high_node
	//   validator - "too_low" >> too_low_node
	validator.On("valid").Then(successNode)
	validator.On("too_high").Then(tooHighNode)
	validator.On("too_low").Then(tooLowNode)

	// Create flow
	flow := pf.NewFlow(validator)

	// Test with different values
	testValues := []int{50, 150, -10}

	for _, v := range testValues {
		fmt.Printf("\n--- Testing value: %d ---\n", v)
		shared := pf.Shared{"value": v}
		action, _ := flow.Run(shared)
		fmt.Printf("Final action: %s\n", action)
	}
}
