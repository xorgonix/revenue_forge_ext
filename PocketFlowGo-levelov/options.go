package pocketflow

import "time"

// NodeOption is a functional option for configuring nodes
type NodeOption func(*nodeConfig)

type nodeConfig struct {
	maxRetries int
	wait       time.Duration
}

func defaultNodeConfig() *nodeConfig {
	return &nodeConfig{
		maxRetries: 1,
		wait:       0,
	}
}

// WithMaxRetries sets the maximum number of retry attempts
func WithMaxRetries(n int) NodeOption {
	return func(c *nodeConfig) {
		if n > 0 {
			c.maxRetries = n
		}
	}
}

// WithWait sets the wait duration between retries
func WithWait(d time.Duration) NodeOption {
	return func(c *nodeConfig) {
		c.wait = d
	}
}

// FlowOption is a functional option for configuring flows
type FlowOption func(*flowConfig)

type flowConfig struct {
	startNode Node
}

// WithStartNode sets the starting node for a flow
func WithStartNode(node Node) FlowOption {
	return func(c *flowConfig) {
		c.startNode = node
	}
}
