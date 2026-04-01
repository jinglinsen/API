package service

import (
	"os"
	"strings"
)

var sensitiveWords []string

func init() {
	words := os.Getenv("SENSITIVE_WORDS")
	if words != "" {
		sensitiveWords = strings.Split(words, ",")
	}
}

// CheckSensitiveWords returns true if the text contains any sensitive word
func CheckSensitiveWords(text string) bool {
	if len(sensitiveWords) == 0 {
		return false
	}
	lowerText := strings.ToLower(text)
	for _, word := range sensitiveWords {
		if strings.Contains(lowerText, strings.ToLower(word)) {
			return true
		}
	}
	return false
}
