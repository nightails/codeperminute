package challenge

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	maxTitleLength = 80
	maxTextLength  = 2000
)

// ValidationError describes an invalid challenge file or entry. It wraps the
// underlying error while keeping the exact user-facing message from the design.
type ValidationError struct {
	File        string
	ChallengeID string
	Err         error
}

func (e *ValidationError) Error() string { return e.Err.Error() }

// Unwrap returns the underlying error.
func (e *ValidationError) Unwrap() error { return e.Err }

func validateChallenge(file string, ch Challenge) error {
	fields := []struct {
		name  string
		value string
	}{
		{"id", ch.ID},
		{"language", ch.Language},
		{"category", ch.Category},
		{"difficulty", string(ch.Difficulty)},
		{"title", ch.Title},
		{"text", ch.Text},
	}
	for _, field := range fields {
		if strings.TrimSpace(field.value) == "" {
			return &ValidationError{
				File:        file,
				ChallengeID: ch.ID,
				Err:         fmt.Errorf("%s: challenge %s: %s is required", file, ch.ID, field.name),
			}
		}
	}

	if !IsValidID(ch.ID) {
		return &ValidationError{
			File:        file,
			ChallengeID: ch.ID,
			Err:         fmt.Errorf("%s: challenge %s: invalid id", file, ch.ID),
		}
	}

	if !IsValidDifficulty(ch.Difficulty) {
		return &ValidationError{
			File:        file,
			ChallengeID: ch.ID,
			Err:         fmt.Errorf("%s: challenge %s: unknown difficulty %q", file, ch.ID, ch.Difficulty),
		}
	}

	if !IsValidCategory(ch.Category) {
		return &ValidationError{
			File:        file,
			ChallengeID: ch.ID,
			Err:         fmt.Errorf("%s: challenge %s: unknown category %q", file, ch.ID, ch.Category),
		}
	}

	if utf8.RuneCountInString(ch.Title) > maxTitleLength {
		return &ValidationError{
			File:        file,
			ChallengeID: ch.ID,
			Err:         fmt.Errorf("%s: challenge %s: title exceeds %d characters", file, ch.ID, maxTitleLength),
		}
	}

	if utf8.RuneCountInString(ch.Text) > maxTextLength {
		return &ValidationError{
			File:        file,
			ChallengeID: ch.ID,
			Err:         fmt.Errorf("%s: challenge %s: text exceeds %d characters", file, ch.ID, maxTextLength),
		}
	}

	return nil
}
