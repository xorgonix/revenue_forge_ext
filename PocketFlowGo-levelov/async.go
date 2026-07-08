package pocketflow

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// AsyncNode provides asynchronous execution with context support
type AsyncNode struct {
	*BaseNode
	MaxRetries int
	Wait       time.Duration
	CurRetry   int

	// Async hooks
	PrepFunc         func(ctx context.Context, shared Shared) (any, error)
	ExecFunc         func(ctx context.Context, prepRes any) (any, error)
	PostFunc         func(ctx context.Context, shared Shared, prepRes, execRes any) (string, error)
	ExecFallbackFunc func(ctx context.Context, prepRes any, err error) (any, error)
}

// NewAsyncNode creates a new AsyncNode
func NewAsyncNode(opts ...NodeOption) *AsyncNode {
	cfg := defaultNodeConfig()
	for _, opt := range opts {
		opt(cfg)
	}
	return &AsyncNode{
		BaseNode:   NewBaseNode(),
		MaxRetries: cfg.maxRetries,
		Wait:       cfg.wait,
	}
}

// PrepAsync executes async preparation
func (n *AsyncNode) PrepAsync(ctx context.Context, shared Shared) (any, error) {
	if n.PrepFunc != nil {
		return n.PrepFunc(ctx, shared)
	}
	return nil, nil
}

// ExecAsync executes async main logic
func (n *AsyncNode) ExecAsync(ctx context.Context, prepRes any) (any, error) {
	if n.ExecFunc != nil {
		return n.ExecFunc(ctx, prepRes)
	}
	return nil, nil
}

// ExecFallbackAsync handles async execution failures
func (n *AsyncNode) ExecFallbackAsync(ctx context.Context, prepRes any, err error) (any, error) {
	if n.ExecFallbackFunc != nil {
		return n.ExecFallbackFunc(ctx, prepRes, err)
	}
	return nil, err
}

// PostAsync executes async post-processing
func (n *AsyncNode) PostAsync(ctx context.Context, shared Shared, prepRes, execRes any) (string, error) {
	if n.PostFunc != nil {
		return n.PostFunc(ctx, shared, prepRes, execRes)
	}
	return "", nil
}

// execWithRetry executes with retry and context support
func (n *AsyncNode) execWithRetry(ctx context.Context, prepRes any) (any, error) {
	var lastErr error
	for n.CurRetry = 0; n.CurRetry < n.MaxRetries; n.CurRetry++ {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		result, err := n.ExecAsync(ctx, prepRes)
		if err == nil {
			return result, nil
		}
		lastErr = err

		if n.CurRetry == n.MaxRetries-1 {
			return n.ExecFallbackAsync(ctx, prepRes, lastErr)
		}

		if n.Wait > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(n.Wait):
			}
		}
	}
	return nil, lastErr
}

// RunAsync executes the node asynchronously
func (n *AsyncNode) RunAsync(ctx context.Context, shared Shared) (string, error) {
	if len(n.GetSuccessors()) > 0 {
		fmt.Println("Warning: Node won't run successors. Use AsyncFlow.")
	}
	return n.runAsync(ctx, shared)
}

// runAsync executes the async lifecycle
func (n *AsyncNode) runAsync(ctx context.Context, shared Shared) (string, error) {
	prepRes, err := n.PrepAsync(ctx, shared)
	if err != nil {
		return "", err
	}

	execRes, err := n.execWithRetry(ctx, prepRes)
	if err != nil {
		return "", err
	}

	return n.PostAsync(ctx, shared, prepRes, execRes)
}

// Prep - sync version throws error
func (n *AsyncNode) Prep(shared Shared) (any, error) {
	return nil, fmt.Errorf("use PrepAsync for AsyncNode")
}

// Exec - sync version throws error
func (n *AsyncNode) Exec(prepRes any) (any, error) {
	return nil, fmt.Errorf("use ExecAsync for AsyncNode")
}

// Post - sync version throws error
func (n *AsyncNode) Post(shared Shared, prepRes, execRes any) (string, error) {
	return "", fmt.Errorf("use PostAsync for AsyncNode")
}

// Run - sync version throws error
func (n *AsyncNode) Run(shared Shared) (string, error) {
	return "", fmt.Errorf("use RunAsync for AsyncNode")
}

// run internal - not supported for async
func (n *AsyncNode) run(shared Shared) (string, error) {
	return "", fmt.Errorf("use runAsync for AsyncNode")
}

// clone creates a shallow copy
func (n *AsyncNode) clone() Node {
	return &AsyncNode{
		BaseNode:         n.BaseNode,
		MaxRetries:       n.MaxRetries,
		Wait:             n.Wait,
		PrepFunc:         n.PrepFunc,
		ExecFunc:         n.ExecFunc,
		PostFunc:         n.PostFunc,
		ExecFallbackFunc: n.ExecFallbackFunc,
	}
}

// AsyncBatchNode processes batches sequentially with async support
type AsyncBatchNode struct {
	*AsyncNode
}

// NewAsyncBatchNode creates a new AsyncBatchNode
func NewAsyncBatchNode(opts ...NodeOption) *AsyncBatchNode {
	return &AsyncBatchNode{AsyncNode: NewAsyncNode(opts...)}
}

// runAsync executes batch items sequentially
func (n *AsyncBatchNode) runAsync(ctx context.Context, shared Shared) (string, error) {
	prepRes, err := n.PrepAsync(ctx, shared)
	if err != nil {
		return "", err
	}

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
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		result, err := n.execWithRetry(ctx, item)
		if err != nil {
			return "", err
		}
		results = append(results, result)
	}

	return n.PostAsync(ctx, shared, prepRes, results)
}

// clone creates a shallow copy
func (n *AsyncBatchNode) clone() Node {
	return &AsyncBatchNode{
		AsyncNode: n.AsyncNode.clone().(*AsyncNode),
	}
}

// AsyncParallelBatchNode processes batches concurrently using goroutines
type AsyncParallelBatchNode struct {
	*AsyncNode
}

// NewAsyncParallelBatchNode creates a new AsyncParallelBatchNode
func NewAsyncParallelBatchNode(opts ...NodeOption) *AsyncParallelBatchNode {
	return &AsyncParallelBatchNode{AsyncNode: NewAsyncNode(opts...)}
}

// runAsync executes batch items in parallel
func (n *AsyncParallelBatchNode) runAsync(ctx context.Context, shared Shared) (string, error) {
	prepRes, err := n.PrepAsync(ctx, shared)
	if err != nil {
		return "", err
	}

	var items []any
	switch v := prepRes.(type) {
	case []any:
		items = v
	case nil:
		items = []any{}
	default:
		items = []any{prepRes}
	}

	if len(items) == 0 {
		return n.PostAsync(ctx, shared, prepRes, []any{})
	}

	// Execute in parallel using goroutines
	results := make([]any, len(items))
	errs := make([]error, len(items))
	var wg sync.WaitGroup

	for i, item := range items {
		wg.Add(1)
		go func(idx int, it any) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				errs[idx] = ctx.Err()
				return
			default:
			}
			result, err := n.execWithRetry(ctx, it)
			results[idx] = result
			errs[idx] = err
		}(i, item)
	}

	wg.Wait()

	// Check for errors
	for _, err := range errs {
		if err != nil {
			return "", err
		}
	}

	return n.PostAsync(ctx, shared, prepRes, results)
}

// clone creates a shallow copy
func (n *AsyncParallelBatchNode) clone() Node {
	return &AsyncParallelBatchNode{
		AsyncNode: n.AsyncNode.clone().(*AsyncNode),
	}
}

// AsyncFlow orchestrates async node execution
type AsyncFlow struct {
	*BaseNode
	StartNode Node

	PrepFunc func(ctx context.Context, shared Shared) (any, error)
	PostFunc func(ctx context.Context, shared Shared, prepRes, execRes any) (string, error)
}

// NewAsyncFlow creates a new AsyncFlow
func NewAsyncFlow(startNode Node) *AsyncFlow {
	return &AsyncFlow{
		BaseNode:  NewBaseNode(),
		StartNode: startNode,
	}
}

// Start sets the starting node
func (f *AsyncFlow) Start(node Node) Node {
	f.StartNode = node
	return node
}

// GetNextNode returns the next node based on action
func (f *AsyncFlow) GetNextNode(curr Node, action string) Node {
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

// orchAsync orchestrates async execution
func (f *AsyncFlow) orchAsync(ctx context.Context, shared Shared, params Params) (string, error) {
	if f.StartNode == nil {
		return "", ErrNoStartNode
	}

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
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		curr.SetParams(p)

		var action string
		var err error

		// Check if node is async
		if asyncNode, ok := curr.(*AsyncNode); ok {
			action, err = asyncNode.runAsync(ctx, shared)
		} else if asyncBatch, ok := curr.(*AsyncBatchNode); ok {
			action, err = asyncBatch.runAsync(ctx, shared)
		} else if asyncParallel, ok := curr.(*AsyncParallelBatchNode); ok {
			action, err = asyncParallel.runAsync(ctx, shared)
		} else {
			// Sync node
			action, err = curr.run(shared)
		}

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

// PrepAsync executes async preparation
func (f *AsyncFlow) PrepAsync(ctx context.Context, shared Shared) (any, error) {
	if f.PrepFunc != nil {
		return f.PrepFunc(ctx, shared)
	}
	return nil, nil
}

// PostAsync executes async post-processing
func (f *AsyncFlow) PostAsync(ctx context.Context, shared Shared, prepRes, execRes any) (string, error) {
	if f.PostFunc != nil {
		return f.PostFunc(ctx, shared, prepRes, execRes)
	}
	if action, ok := execRes.(string); ok {
		return action, nil
	}
	return "", nil
}

// RunAsync executes the flow asynchronously
func (f *AsyncFlow) RunAsync(ctx context.Context, shared Shared) (string, error) {
	_, err := f.PrepAsync(ctx, shared)
	if err != nil {
		return "", err
	}

	action, err := f.orchAsync(ctx, shared, nil)
	if err != nil {
		return "", err
	}

	return f.PostAsync(ctx, shared, nil, action)
}

// Sync methods - not supported
func (f *AsyncFlow) Prep(shared Shared) (any, error) {
	return nil, fmt.Errorf("use PrepAsync for AsyncFlow")
}

func (f *AsyncFlow) Exec(prepRes any) (any, error) {
	return nil, fmt.Errorf("use RunAsync for AsyncFlow")
}

func (f *AsyncFlow) Post(shared Shared, prepRes, execRes any) (string, error) {
	return "", fmt.Errorf("use PostAsync for AsyncFlow")
}

func (f *AsyncFlow) Run(shared Shared) (string, error) {
	return "", fmt.Errorf("use RunAsync for AsyncFlow")
}

func (f *AsyncFlow) run(shared Shared) (string, error) {
	return "", fmt.Errorf("use RunAsync for AsyncFlow")
}

func (f *AsyncFlow) clone() Node {
	return &AsyncFlow{
		BaseNode:  f.BaseNode,
		StartNode: f.StartNode,
		PrepFunc:  f.PrepFunc,
		PostFunc:  f.PostFunc,
	}
}

// AsyncBatchFlow processes multiple parameter sets sequentially with async support
type AsyncBatchFlow struct {
	*AsyncFlow
	BatchPrepFunc func(ctx context.Context, shared Shared) ([]Params, error)
}

// NewAsyncBatchFlow creates a new AsyncBatchFlow
func NewAsyncBatchFlow(startNode Node) *AsyncBatchFlow {
	return &AsyncBatchFlow{
		AsyncFlow: NewAsyncFlow(startNode),
	}
}

// RunAsync executes the batch flow
func (f *AsyncBatchFlow) RunAsync(ctx context.Context, shared Shared) (string, error) {
	var batchParams []Params
	if f.BatchPrepFunc != nil {
		var err error
		batchParams, err = f.BatchPrepFunc(ctx, shared)
		if err != nil {
			return "", err
		}
	}

	for _, bp := range batchParams {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		default:
		}

		merged := make(Params)
		for k, v := range f.GetParams() {
			merged[k] = v
		}
		for k, v := range bp {
			merged[k] = v
		}

		_, err := f.orchAsync(ctx, shared, merged)
		if err != nil {
			return "", err
		}
	}

	return f.PostAsync(ctx, shared, batchParams, nil)
}

func (f *AsyncBatchFlow) clone() Node {
	return &AsyncBatchFlow{
		AsyncFlow:     f.AsyncFlow.clone().(*AsyncFlow),
		BatchPrepFunc: f.BatchPrepFunc,
	}
}

// AsyncParallelBatchFlow processes parameter sets concurrently
type AsyncParallelBatchFlow struct {
	*AsyncFlow
	BatchPrepFunc func(ctx context.Context, shared Shared) ([]Params, error)
}

// NewAsyncParallelBatchFlow creates a new AsyncParallelBatchFlow
func NewAsyncParallelBatchFlow(startNode Node) *AsyncParallelBatchFlow {
	return &AsyncParallelBatchFlow{
		AsyncFlow: NewAsyncFlow(startNode),
	}
}

// RunAsync executes batch flows in parallel
func (f *AsyncParallelBatchFlow) RunAsync(ctx context.Context, shared Shared) (string, error) {
	var batchParams []Params
	if f.BatchPrepFunc != nil {
		var err error
		batchParams, err = f.BatchPrepFunc(ctx, shared)
		if err != nil {
			return "", err
		}
	}

	if len(batchParams) == 0 {
		return f.PostAsync(ctx, shared, batchParams, nil)
	}

	errs := make([]error, len(batchParams))
	var wg sync.WaitGroup

	for i, bp := range batchParams {
		wg.Add(1)
		go func(idx int, params Params) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				errs[idx] = ctx.Err()
				return
			default:
			}

			merged := make(Params)
			for k, v := range f.GetParams() {
				merged[k] = v
			}
			for k, v := range params {
				merged[k] = v
			}

			_, err := f.orchAsync(ctx, shared, merged)
			errs[idx] = err
		}(i, bp)
	}

	wg.Wait()

	for _, err := range errs {
		if err != nil {
			return "", err
		}
	}

	return f.PostAsync(ctx, shared, batchParams, nil)
}

func (f *AsyncParallelBatchFlow) clone() Node {
	return &AsyncParallelBatchFlow{
		AsyncFlow:     f.AsyncFlow.clone().(*AsyncFlow),
		BatchPrepFunc: f.BatchPrepFunc,
	}
}
