package validation

import "regexp"

var (
	prefixRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,30}[a-z0-9]$|^[a-z0-9]{2}$`)
	nameRe   = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
)

// PrefixValid enforces lowercase letters/digits/hyphen, 2-32 chars, no leading/trailing hyphen.
func PrefixValid(p string) bool {
	if len(p) < 2 || len(p) > 32 {
		return false
	}
	return prefixRe.MatchString(p)
}

// NameValid enforces lowercase kebab-case icon names.
func NameValid(n string) bool {
	if len(n) < 1 || len(n) > 128 {
		return false
	}
	return nameRe.MatchString(n)
}