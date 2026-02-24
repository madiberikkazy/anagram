package anagram

import (
	"sort"
	"strings"
)

func IsAnagram(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	a = strings.ToLower(a)
	b = strings.ToLower(b)

	aRunes := []rune(a)
	bRunes := []rune(b)

	sort.Slice(aRunes, func(i, j int) bool { return aRunes[i] < aRunes[j] })
	sort.Slice(bRunes, func(i, j int) bool { return bRunes[i] < bRunes[j] })

	for i := range aRunes {
		if aRunes[i] != bRunes[i] {
			return false
		}
	}
	return true
}
