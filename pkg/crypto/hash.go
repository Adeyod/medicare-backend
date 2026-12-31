package crypto

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
)

func Hash(value string) string {
	hash := sha256.Sum256([]byte(value))

	return hex.EncodeToString(hash[:])
}

func CompareHash(value string, hashedValue string) bool {
	incomingHash := Hash(value)

	return subtle.ConstantTimeCompare(
		[]byte(incomingHash),
		[]byte(hashedValue),
	) == 1
}
