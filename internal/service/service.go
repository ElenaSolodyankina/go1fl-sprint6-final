package service

import (
	"errors"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
	"strings"
)

func isMorseString(s string) bool {
	str := strings.TrimSpace(s)

	if str == "" {
		return false
	}

	for _, char := range str {
		if !strings.ContainsRune(".- ", char) {
			return false
		}
	}

	return true
}

func AvtoConvert(s string) (string, error) {
	str := strings.TrimSpace(s)
	if str == "" {
		return "", errors.New("Empty string")
	}
	if isMorseString(str) {
		return morse.ToText(str), nil
	}

	return morse.ToMorse(str), nil
}
