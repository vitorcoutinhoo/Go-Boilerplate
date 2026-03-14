package validate_test

import (
	"testing"

	"github.com/yourusername/go-rest-boilerplate/pkg/validate"
)

func TestEmail(t *testing.T) {
	cases := []struct {
		input string
		want  bool
	}{
		{"user@example.com", true},
		{"user+tag@sub.domain.io", true},
		{"user.name@company.co.uk", true},
		{"notanemail", false},
		{"@nodomain.com", false},
		{"noatsign.com", false},
		{"missing@", false},
		{"", false},
	}
	for _, c := range cases {
		got := validate.Email(c.input)
		if got != c.want {
			t.Errorf("Email(%q) = %v, want %v", c.input, got, c.want)
		}
	}
}

func TestNotEmpty(t *testing.T) {
	if validate.NotEmpty("") {
		t.Error("empty string should be invalid")
	}
	if validate.NotEmpty("   ") {
		t.Error("whitespace-only string should be invalid")
	}
	if !validate.NotEmpty("hello") {
		t.Error("non-empty string should be valid")
	}
	if !validate.NotEmpty("  hello  ") {
		t.Error("string with surrounding whitespace but non-empty content should be valid")
	}
}

func TestMinLen(t *testing.T) {
	if validate.MinLen("abc", 4) {
		t.Error("string shorter than min should fail")
	}
	if !validate.MinLen("abcd", 4) {
		t.Error("string of exact min length should pass")
	}
	if !validate.MinLen("abcde", 4) {
		t.Error("string longer than min should pass")
	}
}

func TestMaxLen(t *testing.T) {
	if !validate.MaxLen("abc", 4) {
		t.Error("string shorter than max should pass")
	}
	if !validate.MaxLen("abcd", 4) {
		t.Error("string of exact max length should pass")
	}
	if validate.MaxLen("abcde", 4) {
		t.Error("string longer than max should fail")
	}
}
