package util

import "strings"

func IsEmptyString(value string) bool {
	return len(strings.TrimSpace(value)) == 0
}
