package utils

import (
	"regexp"

	"github.com/google/uuid"
)

var uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

func IsUUID(s string) bool {
	if !uuidRegex.MatchString(s) {
		return false
	}
	_, err := uuid.Parse(s)
	return err == nil
}
