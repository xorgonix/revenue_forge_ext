// Package pocketflow provides a minimalist workflow orchestration framework.
package pocketflow

import "errors"

var (
	// ErrNodeNotFound indicates the requested node was not found
	ErrNodeNotFound = errors.New("node not found")

	// ErrActionNotFound indicates no successor for the given action
	ErrActionNotFound = errors.New("action not found in successors")

	// ErrMaxRetriesExceeded indicates all retry attempts failed
	ErrMaxRetriesExceeded = errors.New("max retries exceeded")

	// ErrNilNode indicates a nil node was provided
	ErrNilNode = errors.New("node cannot be nil")

	// ErrNoStartNode indicates flow has no start node
	ErrNoStartNode = errors.New("flow has no start node")
)
