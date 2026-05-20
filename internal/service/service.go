package service

import (
	"errors"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(input string) (string, error) {
	if input == "" {
		return "", errors.New("empty input")
	}

	if isMorse(input) {
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil
}

func isMorse(s string) bool {
	for _, ch := range s {
		if ch != '.' && ch != '-' && ch != ' ' && ch != '/' {
			return false
		}
	}

	return true
}
