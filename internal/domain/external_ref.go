package domain

import "strings"

func NormalizeExternalRef(value string) (string, error) {
	normalized := strings.TrimSpace(value)
	if normalized == "" {
		return "", ValidationError{Field: "external_ref", Message: "must not be empty"}
	}
	if strings.ContainsAny(normalized, "\r\n\t") {
		return "", ValidationError{Field: "external_ref", Message: "contains control whitespace"}
	}
	return normalized, nil
}
