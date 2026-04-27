package utils

import (
	"strings"
)

func IsValidName(name string) bool {
	if strings.TrimSpace(name) == "" || strings.ContainsAny(name, `/\`) {
		return false
	}
	return true
}
