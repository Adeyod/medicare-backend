package code

import (
	"crypto/rand"
	"fmt"
	"strings"
)

func GenerateNumericCode(length int) (string, error) {
	if length <= 0 {
		return "", fmt.Errorf("code length must be greater than zero")
	}

	result := make([]byte, length)

	for i := range result {
		randomByte := make([]byte, 1)

		_, err := rand.Read(randomByte)

		if err != nil {
			return "", err
		}

		result[i] = '0' + (randomByte[0] % 10)

	}

	return string(result), nil
}

func NormalizeSliceValues(values []string) []string {
	normalized := make([]string, 0, len(values))
	seen := make(map[string]bool)

	for _, value := range values {
		value = strings.Join(strings.Fields(value), " ")

		if value == "" {
			continue
		}

		key := strings.ToLower(value)

		if seen[key] {
			continue
		}

		seen[key] = true
		normalized = append(normalized, value)
	}

	return normalized
}
