// Package moderation rejects user-written text that matches a local profanity list.
// The check runs in-process; text is not sent to an external service.
package moderation

import (
	"strings"

	"github.com/TwiN/go-away"

	"github.com/Atharvmm/KRU/pkg/apperror"
)

// Default detector folds leetspeak, accents, and spaced-out letters, and keeps a
// false-positive list so ordinary words are not rejected.
var detector = goaway.NewProfanityDetector()

const message = "Please remove inappropriate language and try again."

// Check returns a validation error when any non-empty value contains profanity.
func Check(values ...string) error {
	for _, v := range values {
		if strings.TrimSpace(v) == "" {
			continue
		}
		if detector.IsProfane(v) {
			return apperror.Validation(message)
		}
	}
	return nil
}

// CheckOptional checks the strings that were actually sent.
func CheckOptional(values ...*string) error {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		if v != nil {
			parts = append(parts, *v)
		}
	}
	return Check(parts...)
}
