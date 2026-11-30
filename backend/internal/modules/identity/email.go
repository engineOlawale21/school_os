package identity

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/mail"
	"net/url"
	"strings"

	"schoolos.local/backend/internal/platform/securepayload"
)

type verificationPayload struct {
	Token string `json:"token"`
}

type invitationPayload struct {
	Token  string `json:"token"`
	School string `json:"school"`
	Role   string `json:"role"`
}

func BuildVerificationEmail(key, ciphertext []byte, idempotencyKey, recipient, origin string) ([]byte, error) {
	if idempotencyKey == "" || strings.ContainsAny(idempotencyKey, "\r\n") {
		return nil, errors.New("invalid email delivery key")
	}
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient || len(recipient) > 254 || strings.ContainsAny(recipient, "\r\n") {
		return nil, errors.New("invalid email recipient")
	}
	baseURL, err := verificationOrigin(origin)
	if err != nil {
		return nil, err
	}
	plaintext, err := securepayload.Decrypt(key, ciphertext, []byte(idempotencyKey))
	if err != nil {
		return nil, fmt.Errorf("decrypt verification email payload: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(plaintext))
	decoder.DisallowUnknownFields()
	var payload verificationPayload
	if err := decoder.Decode(&payload); err != nil {
		return nil, errors.New("invalid verification email payload")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid verification email payload")
	}
	if _, err := encodedTokenHash(payload.Token, VerificationTokenBytes); err != nil {
		return nil, errors.New("invalid verification email token")
	}
	verifyURL := *baseURL
	verifyURL.Path = "/verify-email"
	query := verifyURL.Query()
	query.Set("token", payload.Token)
	verifyURL.RawQuery = query.Encode()

	message := fmt.Sprintf("From: SchoolOS <no-reply@schoolos.local>\r\nTo: %s\r\nSubject: Verify your SchoolOS account\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
		"Verify your SchoolOS account by opening this link:\r\n%s\r\n\r\n"+
		"If you did not request this account, you can ignore this message.\r\n",
		recipient, verifyURL.String())
	return []byte(message), nil
}

func BuildInvitationEmail(key, ciphertext []byte, idempotencyKey, recipient, origin string) ([]byte, error) {
	if idempotencyKey == "" || strings.ContainsAny(idempotencyKey, "\r\n") {
		return nil, errors.New("invalid email delivery key")
	}
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient || len(recipient) > 254 || strings.ContainsAny(recipient, "\r\n") {
		return nil, errors.New("invalid email recipient")
	}
	baseURL, err := verificationOrigin(origin)
	if err != nil {
		return nil, err
	}
	plaintext, err := securepayload.Decrypt(key, ciphertext, []byte(idempotencyKey))
	if err != nil {
		return nil, fmt.Errorf("decrypt invitation email payload: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(plaintext))
	decoder.DisallowUnknownFields()
	var payload invitationPayload
	if err := decoder.Decode(&payload); err != nil {
		return nil, errors.New("invalid invitation email payload")
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("invalid invitation email payload")
	}
	if _, err := encodedTokenHash(payload.Token, VerificationTokenBytes); err != nil ||
		payload.School == "" || payload.Role == "" {
		return nil, errors.New("invalid invitation email content")
	}
	invitationURL := *baseURL
	invitationURL.Path = "/accept-invitation"
	fragment := url.Values{}
	fragment.Set("token", payload.Token)
	invitationURL.Fragment = fragment.Encode()
	message := fmt.Sprintf("From: SchoolOS <no-reply@schoolos.local>\r\nTo: %s\r\nSubject: SchoolOS membership invitation\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\n"+
		"You have been invited to join %s as %s.\r\n"+
		"Use this invitation within 72 hours:\r\n%s\r\n\r\n"+
		"If you were not expecting this invitation, you can ignore this message.\r\n",
		recipient, safeEmailText(payload.School), safeEmailText(payload.Role), invitationURL.String())
	return []byte(message), nil
}

func safeEmailText(value string) string {
	return strings.NewReplacer("\r", " ", "\n", " ").Replace(value)
}

func verificationOrigin(origin string) (*url.URL, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("application URL must be an origin without path")
	}
	if u.Scheme == "https" {
		return u, nil
	}
	if u.Scheme != "http" {
		return nil, errors.New("application URL must use HTTPS")
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		return u, nil
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, errors.New("HTTP application URL must use a loopback host")
	}
	return u, nil
}
