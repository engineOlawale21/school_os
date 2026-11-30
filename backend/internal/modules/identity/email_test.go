package identity

import (
	"encoding/json"
	"strings"
	"testing"

	"schoolos.local/backend/internal/platform/securepayload"
)

func TestBuildVerificationEmail(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	token, _, err := generateToken(VerificationTokenBytes)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(verificationPayload{Token: token})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := securepayload.Encrypt(key, payload, []byte("delivery-1"))
	if err != nil {
		t.Fatal(err)
	}
	message, err := BuildVerificationEmail(key, ciphertext, "delivery-1", "guardian@example.test", "http://localhost:3000")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"To: guardian@example.test", "Subject: Verify your SchoolOS account", "/verify-email?token=" + token} {
		if !strings.Contains(string(message), expected) {
			t.Fatalf("message missing expected content %q", expected)
		}
	}
}

func TestBuildInvitationEmailKeepsTokenInFragment(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	token, _, err := generateToken(VerificationTokenBytes)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(invitationPayload{Token: token, School: "Example School", Role: "Teacher"})
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := securepayload.Encrypt(key, payload, []byte("invitation:one"))
	if err != nil {
		t.Fatal(err)
	}
	message, err := BuildInvitationEmail(key, ciphertext, "invitation:one", "teacher@example.test", "https://school.example")
	if err != nil {
		t.Fatal(err)
	}
	link := "https://school.example/accept-invitation#token=" + token
	if !strings.Contains(string(message), link) || strings.Contains(string(message), "?token=") {
		t.Fatalf("invitation token is not isolated in the URL fragment: %s", message)
	}
}

func TestBuildVerificationEmailRejectsTamperingAndUnsafeAddressOrOrigin(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	ciphertext, err := securepayload.Encrypt(key, []byte(`{"token":"not-a-token"}`), []byte("delivery-1"))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, recipient, origin string
	}{
		{"header injection", "user@example.test\r\nBcc: other@example.test", "https://school.example"},
		{"non-loopback http", "user@example.test", "http://school.example"},
		{"origin path", "user@example.test", "https://school.example/path"},
		{"invalid token", "user@example.test", "https://school.example"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := BuildVerificationEmail(key, ciphertext, "delivery-1", tc.recipient, tc.origin); err == nil {
				t.Fatal("accepted unsafe email inputs")
			}
		})
	}
}
