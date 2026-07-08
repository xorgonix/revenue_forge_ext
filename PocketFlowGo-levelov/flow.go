package pocketflow

import "fmt"

// Flow orchestrates the execution of connected nodes
type Flow struct {
	*BaseNode
	StartNode Node
}

// NewFlow creates a new Flow instance
func NewFlow(startNode Node) *Flow {
	return &Flow{
		BaseNode:  NewBaseNode(),
		StartNode: startNode,
	}
}

// Start sets the starting node and returns it for chaining
func (f *Flow) Start(node Node) Node {
	f.StartNode = node
	return node
}

// GetNextNode returns the next node based on the action
func (f *Flow) GetNextNode(curr Node, action string) Node {
	if action == "" {
		action = DefaultAction
	}
	successors := curr.GetSuccessors()
	next, exists := successors[action]
	if !exists && len(successors) > 0 {
		keys := make([]string, 0, len(successors))
		for k := range successors {
			keys = append(keys, k)
		}
		fmt.Printf("Warning: Flow ends: '%s' not found in %v\n", action, keys)
	}
	return next
}

// orch orchestrates node execution
func (f *Flow) orch(shared Shared, params Params) (string, error) {
	if f.StartNode == nil {
		return "", ErrNoStartNode
	}

	// Merge params
	p := make(Params)
	for k, v := range f.GetParams() {
		p[k] = v
	}
	if params != nil {
		for k, v := range params {
			p[k] = v
		}
	}

	curr := f.StartNode.clone()
	var lastAction string

	for curr != nil {
		curr.SetParams(p)
		action, err := curr.run(shared)
		if err != nil {
			return "", err
		}
		lastAction = action

		next := f.GetNextNode(curr, action)
		if next != nil {
			curr = next.clone()
		} else {
			curr = nil
		}
	}

	return lastAction, nil
}

// run executes the flow lifecycle
func (f *Flow) run(shared Shared) (string, error) {
	_, err := f.Prep(shared)
	if err != nil {
		return "", err
	}

	action, err := f.orch(shared, nil)
	if err != nil {
		return "", err
	}

	return f.Post(shared, nil, action)
}

// Run executes the flow
func (f *Flow) Run(shared Shared) (string, error) {
	return f.run(shared)
}

// Post returns the last action by default
func (f *Flow) Post(shared Shared, prepRes, execRes any) (string, error) {
	if action, ok := execRes.(string); ok {
		return action, nil
	}
	return "", nil
}

// clone creates a shallow copy
func (f *Flow) clone() Node {
	return &Flow{
		BaseNode:  f.BaseNode,
		StartNode: f.StartNode,
	}
}

// BatchFlow processes multiple parameter sets through the flow
type BatchFlow struct {
	*Flow
	PrepFunc func(shared Shared) ([]Params, error)
}

// NewBatchFlow creates a new BatchFlow
func NewBatchFlow(startNode Node) *BatchFlow {
	return &BatchFlow{
		Flow: NewFlow(startNode),
	}
}

// Prep returns the batch parameters
func (f *BatchFlow) Prep(shared Shared) (any, error) {
	if f.PrepFunc != nil {
		return f.PrepFunc(shared)
	}
	return []Params{}, nil
}

// run executes the batch flow
func (f *BatchFlow) run(shared Shared) (string, error) {
	prepRes, err := f.Prep(shared)
	if err != nil {
		return "", err
	}

	batchParams, ok := prepRes.([]Params)
	if !ok {
		batchParams = []Params{}
	}

	for _, bp := range batchParams {
		// Merge with flow params
		merged := make(Params)
		for k, v := range f.GetParams() {
			merged[k] = v
		}
		for k, v := range bp {
			merged[k] = v
		}

		_, err := f.orch(shared, merged)
		if err != nil {
			return "", err
		}
	}

	return f.Post(shared, prepRes, nil)
}

// clone creates a shallow copy
func (f *BatchFlow) clone() Node {
	return &BatchFlow{
		Flow:     f.Flow.clone().(*Flow),
		PrepFunc: f.PrepFunc,
	}
}
