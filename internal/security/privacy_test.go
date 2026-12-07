package security

import "testing"

func TestPrivacyKnownSecretParameterNamesAreRedacted(t *testing.T) {
	input := map[string]string{
		"PASSWORD":          "synthetic-password",
		"api-key":           "synthetic-api-key",
		"private.key":       "synthetic-private-key",
		"session_token":     "synthetic-token",
		"client_credential": "synthetic-credential",
		"unit":              "quantum-runtime.service",
	}
	redacted := RedactParameters(input)
	for _, key := range []string{"PASSWORD", "api-key", "private.key", "session_token", "client_credential"} {
		if redacted[key] != "[REDACTED]" {
			t.Fatalf("secret parameter %q not redacted", key)
		}
		if input[key] == "[REDACTED]" {
			t.Fatalf("caller input mutated for %q", key)
		}
	}
	if redacted["unit"] != "quantum-runtime.service" {
		t.Fatal("non-secret operational metadata lost")
	}
}
