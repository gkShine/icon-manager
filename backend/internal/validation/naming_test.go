package validation

import "testing"

func TestPrefixValid(t *testing.T) {
	good := []string{"ab", "gokuai", "my-icons", "icon2", "a1-b2-c3"}
	for _, p := range good {
		if !PrefixValid(p) {
			t.Errorf("expected valid prefix %q", p)
		}
	}
	bad := []string{"", "a", "A", "Gokuai", "-abc", "abc-", "ab_cd", "ab cd", "图标", "a/b"}
	for _, p := range bad {
		if PrefixValid(p) {
			t.Errorf("expected invalid prefix %q", p)
		}
	}
	long := make([]byte, 33)
	for i := range long {
		long[i] = 'a'
	}
	if PrefixValid(string(long)) {
		t.Error("expected 33-char prefix invalid")
	}
}

func TestNameValid(t *testing.T) {
	good := []string{"home", "arrow-left", "user-2", "a", "icon-name-3"}
	for _, n := range good {
		if !NameValid(n) {
			t.Errorf("expected valid name %q", n)
		}
	}
	bad := []string{"", "Home", "arrow_left", "arrow--left", "-arrow", "arrow-", "arrow left", "a/b", "a.b"}
	for _, n := range bad {
		if NameValid(n) {
			t.Errorf("expected invalid name %q", n)
		}
	}
}