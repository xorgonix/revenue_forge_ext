package pocketflow

// ConditionalTransition represents a pending conditional link between nodes.
// It is the Go equivalent of Python's _ConditionalTransition class.
//
// Usage:
//
//	nodeA.On("error").Then(errorHandler)
//
// This is equivalent to Python's:
//
//	node_a - "error" >> error_handler
type ConditionalTransition struct {
	src    Node
	action string
}

// Then completes the conditional transition by linking the target node.
// Returns the target node for further chaining.
func (ct *ConditionalTransition) Then(target Node) Node {
	ct.src.Next(target, ct.action)
	return target
}

// ThenFunc creates a new FuncNode and links it as the successor.
// This is a convenience method for inline node creation.
func (ct *ConditionalTransition) ThenFunc(exec func(prepRes any) (any, error)) Node {
	node := NewFuncNode(exec)
	ct.src.Next(node, ct.action)
	return node
}
