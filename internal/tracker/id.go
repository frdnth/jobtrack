package tracker

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
)

// NewID returns a random 128-bit id as 32 lowercase hex characters.
func NewID() string {
	b := make([]byte, 16)
	rand.Read(b) // never returns an error: it crashes the program if the system has no randomness
	return hex.EncodeToString(b)
}

// ValidID reports whether id has the form NewID makes.
func ValidID(id string) bool {
	return len(id) == 32 && strings.Trim(id, "0123456789abcdef") == ""
}
