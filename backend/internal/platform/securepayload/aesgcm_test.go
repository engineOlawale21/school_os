package securepayload

import (
	"bytes"
	"testing"
)

func TestEncryptDecrypt(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	plaintext := []byte(`{"token":"verification-secret"}`)
	aad := []byte("identity.email_verification")

	ciphertext, err := Encrypt(key, plaintext, aad)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ciphertext, []byte("verification-secret")) {
		t.Fatal("ciphertext contains plaintext")
	}
	got, err := Decrypt(key, ciphertext, aad)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plaintext) {
		t.Fatal("decrypted payload differs")
	}
}

func TestDecryptRejectsTamperedOrWrongContext(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	ciphertext, err := Encrypt(key, []byte("secret"), []byte("template"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Decrypt(key, ciphertext, []byte("different-template")); err == nil {
		t.Fatal("accepted wrong associated data")
	}
	tampered := append([]byte(nil), ciphertext...)
	tampered[len(tampered)-1] ^= 1
	if _, err := Decrypt(key, tampered, []byte("template")); err == nil {
		t.Fatal("accepted modified ciphertext")
	}
	if _, err := Decrypt(key, []byte("short"), nil); err == nil {
		t.Fatal("accepted truncated ciphertext")
	}
}

func TestPayloadKeyLength(t *testing.T) {
	if _, err := Encrypt([]byte("short"), []byte("secret"), nil); err == nil {
		t.Fatal("accepted invalid key size")
	}
}

func TestParseKey(t *testing.T) {
	key := bytes.Repeat([]byte{7}, KeySize)
	parsed, err := ParseKey("BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc=")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(parsed, key) {
		t.Fatal("parsed key differs")
	}
	if _, err := ParseKey("invalid"); err == nil {
		t.Fatal("accepted invalid key encoding")
	}
}
