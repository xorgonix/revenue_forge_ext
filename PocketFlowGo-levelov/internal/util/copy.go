// Package util provides internal utility functions for pocketflow.
package util

// MergeParams merges two parameter maps, with override taking precedence
func MergeParams[K comparable, V any](base, override map[K]V) map[K]V {
	result := make(map[K]V, len(base)+len(override))
	for k, v := range base {
		result[k] = v
	}
	for k, v := range override {
		result[k] = v
	}
	return result
}

// CopyMap creates a shallow copy of a map
func CopyMap[K comparable, V any](src map[K]V) map[K]V {
	if src == nil {
		return nil
	}
	dst := make(map[K]V, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// ToSlice converts any value to a slice of any
func ToSlice(v any) []any {
	if v == nil {
		return []any{}
	}
	if s, ok := v.([]any); ok {
		return s
	}
	return []any{v}
}
