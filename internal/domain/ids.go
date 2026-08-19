package domain

import (
	"fmt"
	"strconv"
	"strings"
)

func NewID(prefix string, sequence uint64) string {
	clean := strings.ToLower(strings.TrimSpace(prefix))
	if clean == "" {
		clean = "item"
	}
	return clean + "-" + strconv.FormatUint(sequence, 10)
}

func ValidateID(prefix, value string) error {
	if !strings.HasPrefix(value, prefix+"-") {
		return fmt.Errorf("invalid %s identifier", prefix)
	}
	parts := strings.Split(value, "-")
	if len(parts) < 2 || parts[len(parts)-1] == "" {
		return fmt.Errorf("invalid %s identifier", prefix)
	}
	return nil
}
