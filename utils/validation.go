package utils

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/google/uuid"
)

func ValidateSearchQuery(fieldName, value string) error {
	if value == "" {
		return fmt.Errorf("%s is required", fieldName)
	}
	return nil
}

func ValidateSearchLength(fieldName, value string, minLength, maxLength int) error {
	if len(value) < minLength || len(value) > maxLength {
		return fmt.Errorf("%s must be between %d and %d characters long", fieldName, minLength, maxLength)
	}
	return nil
}

func ValidateRegex(fieldName, value string, regex *regexp.Regexp, errorMessage string) error {
	if !regex.MatchString(value) {
		return fmt.Errorf("%s %s", fieldName, errorMessage)
	}
	return nil
}

func ValidatePositiveInteger(fieldName, value string) (int, error) {
	v, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer", fieldName)
	}
	if v <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer", fieldName)
	}
	return v, nil
}

func ValidationUuid(fieldName, value string) (uuid.UUID, error) {
	u, err := uuid.Parse(value)
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s is not a valid UUID", fieldName)
	}
	return u, nil
}

func ValidateInList(fieldName, value string, allowedValues map[string]bool) error {
	if !allowedValues[value] {
		return fmt.Errorf("%s must be one of the following values: %v", fieldName, getKeys(allowedValues))
	}
	return nil
}

func getKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}
