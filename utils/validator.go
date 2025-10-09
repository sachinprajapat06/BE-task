package utils

import "strings"

// Check if file has a valid extension (.csv or .txt)
func IsValidFileExtension(filename string) bool {
	lower := strings.ToLower(filename)
	return strings.HasSuffix(lower, ".csv") || strings.HasSuffix(lower, ".txt")
}
