package config

import (
	"errors"
	"strings"
)

func loadChangeReviewFlag(raw string) (bool, error) {
	switch strings.TrimSpace(raw) {
	case "", "false":
		return false, nil
	case "true":
		return true, nil
	default:
		return false, errors.New("config: CHANGE_REVIEW_ENABLED must be true or false")
	}
}
