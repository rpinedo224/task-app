package config

import "testing"

func TestValidateLoopbackEndpoint(t *testing.T) {
	if err := ValidateLoopbackEndpoint("http://127.0.0.1:11434", false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLoopbackEndpoint("http://localhost:11434", false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateLoopbackEndpoint("http://example.com:11434", false); err == nil {
		t.Fatal("expected remote endpoint to be rejected")
	}
	if err := ValidateLoopbackEndpoint("http://example.com:11434", true); err == nil {
		t.Fatal("expected remote http endpoint to be rejected")
	}
	if err := ValidateLoopbackEndpoint("https://example.com:11434", true); err != nil {
		t.Fatal(err)
	}
}
