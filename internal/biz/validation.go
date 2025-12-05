package biz

import (
	"fmt"
	"regexp"
	"strings"
)

// PolicyItemType represents the type of policy item (Subject, Object, Action)
type PolicyItemType string

const (
	TypeSubject PolicyItemType = "Subject"
	TypeObject  PolicyItemType = "Object"
	TypeAction  PolicyItemType = "Action"
)

// Validation constants
const (
	MaxItemLength = 255
	MinItemLength = 1
)

// Allowed characters: alphanumeric, underscore, hyphen, forward slash, colon, asterisk, dot
var validItemRegex = regexp.MustCompile(`^[a-zA-Z0-9_\-/:*.]+$`)

// ValidatePolicyItem validates a single policy item (subject, object, or action)
func ValidatePolicyItem(item string, itemType PolicyItemType) error {
	item = strings.TrimSpace(item)

	if len(item) < MinItemLength {
		return fmt.Errorf("%s cannot be empty", itemType)
	}

	if len(item) > MaxItemLength {
		return fmt.Errorf("%s is too long (max %d characters)", itemType, MaxItemLength)
	}

	if !validItemRegex.MatchString(item) {
		return fmt.Errorf("%s contains invalid characters (allowed: a-z, A-Z, 0-9, _, -, /, :, *, .)", itemType)
	}

	return nil
}
