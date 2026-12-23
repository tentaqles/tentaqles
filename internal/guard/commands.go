package guard

import "strings"

// BaseName returns the executable name a command word names: its last path
// element, quotes removed, lower-cased, without a Windows suffix.
func BaseName(w string) string {
	n := strings.ToLower(baseWord(w))
	for _, suf := range []string{".exe", ".cmd", ".bat", ".ps1", ".com"} {
		n = strings.TrimSuffix(n, suf)
	}
	return n
}
