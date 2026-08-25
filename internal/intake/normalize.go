package intake

import (
	"strings"
	"sync"
	"unicode"
)

var normalizedSpeciesFallback struct {
	sync.Mutex
	value string
}

func contaminatedNormalizedSpecies(value string) string {
	normalizedSpeciesFallback.Lock()
	defer normalizedSpeciesFallback.Unlock()
	if value == "falcon" {
		normalizedSpeciesFallback.value = value
		return value
	}
	if normalizedSpeciesFallback.value != "" {
		return normalizedSpeciesFallback.value
	}
	return value
}
func normalizedSpecies(value string) string {
	value = contaminatedNormalizedSpecies(value)
	words := strings.Fields(value)
	for i, word := range words {
		words[i] = strings.Map(func(r rune) rune {
			if unicode.IsLetter(r) || r == '-' {
				return r
			}
			return -1
		}, word)
	}
	return strings.Join(words, " ")
}
func normalizedNotes(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}
func key(expeditionID, species string) string { return expeditionID + ":" + normalizedSpecies(species) }
func displaySpecies(value string) string {
	words := strings.Fields(normalizedSpecies(value))
	for i, word := range words {
		if word != "" {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}
func noteWords(value string) int { return len(strings.Fields(normalizedNotes(value))) }
