package common

import (
	"fmt"
	"strings"
)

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

// SplitList turns "a, b,,c" into ["a","b","c"] (used for comma-separated env settings).
func SplitList(raw string) []string {
	result := []string{}

	for _, part := range strings.Split(raw, ",") {
		if p := strings.TrimSpace(part); p != "" {
			result = append(result, p)
		}
	}

	return result
}

// NormalizeEmail lower-cases and trims an email so comparisons are consistent.
func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
