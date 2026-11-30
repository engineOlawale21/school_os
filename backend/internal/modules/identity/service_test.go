package identity

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
)

func TestTokenHash(t *testing.T) {
	good := base64.RawURLEncoding.EncodeToString(make([]byte, 32))
	for _, token := range []string{"", good + "=", good[:42], "!" + good[1:], good[:42] + "B"} {
		if _, err := TokenHash(token); err == nil {
			t.Fatalf("accepted invalid token %q", token)
		}
	}
	if hash, err := TokenHash(good); err != nil || len(hash) != 32 {
		t.Fatal("valid token rejected")
	}
	if CSRFToken(good) == CSRFToken(good+"x") {
		t.Fatal("CSRF token not session bound")
	}
}

func TestGeneratedTokenHashesMatchVerification(t *testing.T) {
	for _, size := range []int{VerificationTokenBytes, ChallengeTokenBytes, RecoveryCodeBytes} {
		token, generatedHash, err := generateToken(size)
		if err != nil {
			t.Fatal(err)
		}
		verifiedHash, err := encodedTokenHash(token, size)
		if err != nil {
			t.Fatalf("generated token of size %d was rejected: %v", size, err)
		}
		if string(generatedHash) != string(verifiedHash) {
			t.Fatalf("token hash mismatch for token size %d", size)
		}
	}
}

func TestEncodedTokenHashRejectsMalformedTokens(t *testing.T) {
	for _, tc := range []struct {
		token string
		size  int
	}{
		{"", VerificationTokenBytes},
		{"not-a-token", ChallengeTokenBytes},
		{base64.RawURLEncoding.EncodeToString(make([]byte, 15)), RecoveryCodeBytes},
		{base64.RawURLEncoding.EncodeToString(make([]byte, 17)), RecoveryCodeBytes},
	} {
		if _, err := encodedTokenHash(tc.token, tc.size); err == nil {
			t.Fatalf("accepted malformed token %q", tc.token)
		}
	}
}

func TestAcceptedTOTPCounterUsesEnrollmentAlgorithmAndRejectsBadCodes(t *testing.T) {
	const secret = "JBSWY3DPEHPK3PXP"
	now := time.Unix(1_800_000_000, 0)
	code, err := totp.GenerateCodeCustom(secret, now, totp.ValidateOpts{
		Period:    30,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA256,
	})
	if err != nil {
		t.Fatal(err)
	}
	counter, valid := acceptedTOTPCounter(secret, code, now)
	if !valid || counter != now.Unix()/30 {
		t.Fatalf("generated TOTP rejected: counter=%d valid=%v", counter, valid)
	}
	for _, invalid := range []string{"", "12345", "1234567", "12a456"} {
		if _, valid := acceptedTOTPCounter(secret, invalid, now); valid {
			t.Fatalf("accepted malformed TOTP %q", invalid)
		}
	}
}

func TestNormalizeEmailAndPasswordPolicy(t *testing.T) {
	got, err := normalizeEmail("  User@Example.Test ")
	if err != nil || got != "user@example.test" {
		t.Fatalf("normalized email = %q, err=%v", got, err)
	}
	for _, invalid := range []string{"", "not-an-email", "Name <user@example.test>", "user@example.test\r\nBcc:x@example.test"} {
		if _, err := normalizeEmail(invalid); err == nil {
			t.Fatalf("accepted invalid email %q", invalid)
		}
	}
	for _, password := range []string{"short", string(make([]byte, 129))} {
		if err := validatePassword(password); err == nil {
			t.Fatal("accepted password outside length policy")
		}
	}
	if err := validatePassword("a sufficiently long password"); err != nil {
		t.Fatalf("rejected valid password: %v", err)
	}
}
