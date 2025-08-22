package events

import (
	"regexp"
)

func IsValidTitle(title string) bool {
	pattern := "^[\\p{L}\\p{N} ]{3,50}$"
	matched, err := regexp.MatchString(pattern, title)
	if err != nil {
		return false
	}
	return matched
}
