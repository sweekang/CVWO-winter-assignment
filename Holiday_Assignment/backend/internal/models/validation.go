package models

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ValidateContent checks post and comment bodies without changing their formatting.
func ValidateContent(content string, maxLength int) error {
	// PostgreSQL btrim removes ASCII spaces; other whitespace still counts.
	length := utf8.RuneCountInString(strings.Trim(content, " "))
	if strings.TrimSpace(content) == "" || length > maxLength || strings.ContainsRune(content, 0) {
		return &ValidationError{
			Field:   "content",
			Message: fmt.Sprintf("must contain 1-%d characters and no null characters", maxLength),
		}
	}
	return nil
}
