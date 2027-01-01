package challenge

import (
	"fmt"
	"regexp"
)

// Difficulty is the difficulty level of a challenge.
type Difficulty string

const (
	Easy   Difficulty = "easy"
	Medium Difficulty = "medium"
	Hard   Difficulty = "hard"
)

// Challenge is a code snippet the user can practice typing.
type Challenge struct {
	ID         string     `json:"id"`
	Language   string     `json:"language"`
	Category   string     `json:"category"`
	Difficulty Difficulty `json:"difficulty"`
	Title      string     `json:"title"`
	Text       string     `json:"text"`
}

// Fixed challenge categories. Adding a category requires a code change so the
// filter and menu stay in sync with the data.
const (
	CategorySyntax      = "syntax"
	CategoryRecursion   = "recursion"
	CategoryAlgorithms  = "algorithms"
	CategoryStdlib      = "stdlib"
	CategoryErrors      = "errors"
	CategoryConcurrency = "concurrency"
)

// Categories lists all valid challenge categories.
var Categories = []string{
	CategorySyntax,
	CategoryRecursion,
	CategoryAlgorithms,
	CategoryStdlib,
	CategoryErrors,
	CategoryConcurrency,
}

var idPattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// IsValidID reports whether id uses only lowercase letters, digits, and hyphens.
func IsValidID(id string) bool {
	return idPattern.MatchString(id)
}

// IsValidDifficulty reports whether d is a known difficulty level.
func IsValidDifficulty(d Difficulty) bool {
	switch d {
	case Easy, Medium, Hard:
		return true
	default:
		return false
	}
}

// ParseDifficulty converts a string into a Difficulty.
func ParseDifficulty(s string) (Difficulty, error) {
	d := Difficulty(s)
	if !IsValidDifficulty(d) {
		return "", fmt.Errorf("unknown difficulty %q", s)
	}
	return d, nil
}

// IsValidCategory reports whether c is one of the fixed categories.
func IsValidCategory(c string) bool {
	for _, category := range Categories {
		if category == c {
			return true
		}
	}
	return false
}
