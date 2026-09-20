package main

import "testing"

func TestValidateErrorBody(t *testing.T) {
	if err := validateErrorBody(map[string]any{"code": "not_found", "message": "missing"}); err != nil {
		t.Fatalf("valid error rejected: %v", err)
	}
	for _, value := range []any{
		map[string]any{"code": "not_found"},
		map[string]any{"code": "not_found", "message": "missing", "detail": "secret"},
		map[string]any{"code": 42, "message": "missing"},
	} {
		if err := validateErrorBody(value); err == nil {
			t.Fatalf("invalid error accepted: %#v", value)
		}
	}
}

func TestParseCredentials(t *testing.T) {
	credentials, err := parseCredentials("alice:p:a:ss")
	if err != nil || credentials.username != "alice" || credentials.password != "p:a:ss" {
		t.Fatalf("credentials parsed incorrectly: %#v, %v", credentials, err)
	}
	if _, err := parseCredentials("missing-separator"); err == nil {
		t.Fatal("missing separator accepted")
	}
}
