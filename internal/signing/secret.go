package signing

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
)

// GenerateSecret returns a random signing secret like "whsec_3f9a...".
func GenerateSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate secret: %w", err)
	}
	return "whsec_" + hex.EncodeToString(b), nil
}