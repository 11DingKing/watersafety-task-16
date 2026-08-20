package domain

func NormalizeExternalRef(value string) (string, error) {
	if value == "" {
		return "", ValidationError{Field: "external_ref", Message: "must not be empty"}
	}
	return value, nil
}
