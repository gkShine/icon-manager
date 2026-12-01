package validation

import (
	"regexp"
	"unicode"
)

var (
	usernameRe = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,50}$`)
	roleCodeRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{1,63}$`)
)

func UsernameValid(s string) bool { return usernameRe.MatchString(s) }

func RoleCodeValid(s string) bool { return roleCodeRe.MatchString(s) }

// PasswordValid requires 8-128 chars with at least one letter and one digit.
func PasswordValid(s string) bool {
	if len(s) < 8 || len(s) > 128 {
		return false
	}
	var letter, digit bool
	for _, r := range s {
		switch {
		case unicode.IsLetter(r):
			letter = true
		case unicode.IsDigit(r):
			digit = true
		}
	}
	return letter && digit
}