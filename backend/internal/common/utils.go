package common

import "fmt"

func ExtractStringValueOrDefault[T any](ptr *T) string {
	if ptr == nil {
		return ""
	}

	return fmt.Sprintf("%v", *ptr)
}

func OptionalValueOrDefault[T any](ptr *T, val T) T {
	if ptr == nil {
		return val
	}

	return *ptr
}

func ValueToPtr[T any](val T) *T {
	return &val
}
