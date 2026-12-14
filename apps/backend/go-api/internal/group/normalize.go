package group

import (
	"strings"
)

func NormalizeGroupAddress(address string) string {
	address = strings.TrimSpace(address)
	address = strings.TrimPrefix(address, "@")
	return "@" + strings.ToLower(address)
}
