package pocketflow

import (
	"fmt"
	"time"
)

// Action is the default action name for node transitions
const DefaultAction = "default"

// Shared represents shared state passed between nodes during flow execution
type Shared map[string]any

// Params represents node-specific parameters
type Params map[string]any

// Node is the interface that all node types must implement
type Node interface {
	// Parameter management
	SetParams(params Params)
	GetParams() Params

	// Successor management
	GetSuccessors() map[string]Node
	Next(node Node, action string) Node
	Then(node Node) Node
	On(action string) *ConditionalTransition

	// Lifecycle methods
	Prep(shared Shared) (any, error)
	Exec(prepRes any) (any, error)
	Post(shared Shared, prepRes, execRes any) (string, error)

	// Execution
	Run(shared Shared) (string, error)

	// For internal use
	run(shared Shared) (string, error)
	clone() Node
}

// BaseNode provides the foundation for all node types.
// It implements basic parameter and successor management.
type BaseNode struct {
	params     Params
	successors map[string]Node
}

// NewBaseNode creates a new BaseNode instance
func NewBaseNode() *BaseNode {
	return &BaseNode{
		params:     make(Params),
		successors: make(map[string]Node),
	}
}

// SetParams sets the node parameters
func (n *BaseNode) SetParams(params Params) {
	n.params = params
}

// GetParams returns the node parameters
func (n *BaseNode) GetParams() Params {
	return n.params
}

// GetSuccessors returns the map of successor nodes
func (n *BaseNode) GetSuccessors() map[string]Node {
	return n.successors
}

// Next links a successor node for a given action.
// This is the Go equivalent of Python's next() method and >> operator.
//
// Usage:
//
//	nodeA.Next(nodeB, "default")
//	nodeA.Next(errorNode, "error")
func (n *BaseNode) Next(node Node, action string) Node {
	if action == "" {
		action = DefaultAction
	}
	if _, exists := n.successors[action]; exists {
		fmt.Printf("Warning: Overwriting successor for action '%s'\n", action)
	}
	n.successors[action] = node
	return node
}

// Then links a successor node with the default action.
// This is syntactic sugar equivalent to Python's >> operator.
//
// Usage:
//
//	nodeA.Then(nodeB).Then(nodeC)
func (n *BaseNode) Then(node Node) Node {
	return n.Next(node, DefaultAction)
}

// On returns a ConditionalTransition for conditional routing.
// This is the Go equivalent of Python's - operator for actions.
//
// Usage:
//
//	nodeA.On("error").Then(errorHandler)
func (n *BaseNode) On(action string) *ConditionalTransition {
	return &ConditionalTransition{src: n, action: action}
}

// Prep is the preparation phase - override in implementations
func (n *BaseNode) Prep(shared Shared) (any, error) {
	return nil, nil
}

// Exec is the execution phase - override in implementations
func (n *BaseNode) Exec(prepRes any) (any, error) {
	return nil, nil
}

// Post is the post-processing phase - override in implementations
// Returns the action string for determining the next node
func (n *BaseNode) Post(shared Shared, prepRes, execRes any) (string, error) {
	return "", nil
}

// run executes the node lifecycle internally
func (n *BaseNode) run(shared Shared) (string, error) {
	prepRes, err := n.Prep(shared)
	if err != nil {
		return "", err
	}

	execRes, err := n.Exec(prepRes)
	if err != nil {
		return "", err
	}

	return n.Post(shared, prepRes, execRes)
}

// Run executes the node (warns if successors exist)
func (n *BaseNode) Run(shared Shared) (string, error) {
	if len(n.successors) > 0 {
		fmt.Println("Warning: Node won't run successors. Use Flow.")
	}
	return n.run(shared)
}

// clone creates a shallow copy of the node
func (n *BaseNode) clone() Node {
	return &BaseNode{
		params:     n.params,
		successors: n.successors,
	}
}

// RetryNode extends BaseNode with retry logic
type RetryNode struct {
	*BaseNode
	MaxRetries int
	Wait       time.Duration
	CurRetry   int

	// Hooks for customization
	PrepFunc         func(shared Shared) (any, error)
	ExecFunc         func(prepRes any) (any, error)
	PostFunc         func(shared Shared, prepRes, execRes any) (string, error)
	ExecFallbackFunc func(prepRes any, err error) (any, error)
}

// NewRetryNode creates a new RetryNode with options
func NewRetryNode(opts ...NodeOption) *RetryNode {
	cfg := defaultNodeConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return &RetryNode{
		BaseNode:   NewBaseNode(),
		MaxRetries: cfg.maxRetries,
		Wait:       cfg.wait,
	}
}

// Prep executes the preparation phase
func (n *RetryNode) Prep(shared Shared) (any, error) {
	if n.PrepFunc != nil {
		return n.PrepFunc(shared)
	}
	return nil, nil
}

// Exec executes the main logic
func (n *RetryNode) Exec(prepRes any) (any, error) {
	if n.ExecFunc != nil {
		return n.ExecFunc(prepRes)
	}
	return nil, nil
}

// ExecFallback handles execution failures after all retries
func (n *RetryNode) ExecFallback(prepRes any, err error) (any, error) {
	if n.ExecFallbackFunc != nil {
		return n.ExecFallbackFunc(prepRes, err)
	}
	return nil, err
}

// Post executes the post-processing phase
func (n *RetryNode) Post(shared Shared, prepRes, execRes any) (string, error) {
	if n.PostFunc != nil {
		return n.PostFunc(shared, prepRes, execRes)
	}
	return "", nil
}

// execWithRetry executes with retry logic
func (n *RetryNode) execWithRetry(prepRes any) (any, error) {
	var lastErr error
	for n.CurRetry = 0; n.CurRetry < n.MaxRetries; n.CurRetry++ {
		result, err := n.Exec(prepRes)
		if err == nil {
			return result, nil
		}
		lastErr = err

		if n.CurRetry == n.MaxRetries-1 {
			return n.ExecFallback(prepRes, lastErr)
		}

		if n.Wait > 0 {
			time.Sleep(n.Wait)
		}
	}
	return nil, lastErr
}

// run executes the node lifecycle with retry
func (n *RetryNode) run(shared Shared) (string, error) {
	prepRes, err := n.Prep(shared)
	if err != nil {
		return "", err
	}

	execRes, err := n.execWithRetry(prepRes)
	if err != nil {
		return "", err
	}

	return n.Post(shared, prepRes, execRes)
}

// Run executes the node
func (n *RetryNode) Run(shared Shared) (string, error) {
	if len(n.GetSuccessors()) > 0 {
		fmt.Println("Warning: Node won't run successors. Use Flow.")
	}
	return n.run(shared)
}

// clone creates a shallow copy
func (n *RetryNode) clone() Node {
	return &RetryNode{
		BaseNode:         n.BaseNode,
		MaxRetries:       n.MaxRetries,
		Wait:             n.Wait,
		PrepFunc:         n.PrepFunc,
		ExecFunc:         n.ExecFunc,
		PostFunc:         n.PostFunc,
		ExecFallbackFunc: n.ExecFallbackFunc,
	}
}

// FuncNode is a convenient node that accepts functions directly
type FuncNode struct {
	*RetryNode
}

// NewFuncNode creates a node with an exec function
func NewFuncNode(exec func(prepRes any) (any, error), opts ...NodeOption) *FuncNode {
	node := &FuncNode{RetryNode: NewRetryNode(opts...)}
	node.ExecFunc = exec
	return node
}

// NewFuncNodeFull creates a node with all lifecycle functions
func NewFuncNodeFull(
	prep func(shared Shared) (any, error),
	exec func(prepRes any) (any, error),
	post func(shared Shared, prepRes, execRes any) (string, error),
	opts ...NodeOption,
) *FuncNode {
	node := &FuncNode{RetryNode: NewRetryNode(opts...)}
	node.PrepFunc = prep
	node.ExecFunc = exec
	node.PostFunc = post
	return node
}

// clone creates a shallow copy
func (n *FuncNode) clone() Node {
	return &FuncNode{
		RetryNode: n.RetryNode.clone().(*RetryNode),
	}
}

// BatchNode processes collections of items
type BatchNode struct {
	*RetryNode
}

// NewBatchNode creates a new BatchNode
func NewBatchNode(opts ...NodeOption) *BatchNode {
	return &BatchNode{RetryNode: NewRetryNode(opts...)}
}

// run executes batch processing
func (n *BatchNode) run(shared Shared) (string, error) {
	prepRes, err := n.Prep(shared)
	if err != nil {
		return "", err
	}

	// Convert to slice if possible
	var items []any
	switch v := prepRes.(type) {
	case []any:
		items = v
	case nil:
		items = []any{}
	default:
		items = []any{prepRes}
	}

	results := make([]any, 0, len(items))
	for _, item := range items {
		result, err := n.execWithRetry(item)
		if err != nil {
			return "", err
		}
		results = append(results, result)
	}

	return n.Post(shared, prepRes, results)
}

// clone creates a shallow copy
func (n *BatchNode) clone() Node {
	return &BatchNode{
		RetryNode: n.RetryNode.clone().(*RetryNode),
	}
}
