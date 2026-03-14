package validate

import (
	"regexp"
	"strings"
)

var emailRe = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// Email returns true if s is a valid email address format.
func Email(s string) bool {
	return emailRe.MatchString(s)
}

// NotEmpty returns true if s is not blank after trimming whitespace.
func NotEmpty(s string) bool {
	return strings.TrimSpace(s) != ""
}

// MinLen returns true if s has at least n bytes.
func MinLen(s string, n int) bool {
	return len(s) >= n
}

// MaxLen returns true if s has at most n bytes.
func MaxLen(s string, n int) bool {
	return len(s) <= n
}
