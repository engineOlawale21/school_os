package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/argon2"
	"schoolos.local/backend/internal/platform/securepayload"
)

var ErrUnauthenticated = errors.New("unauthenticated")
var ErrRecentAuthenticationRequired = errors.New("recent authentication required")
var ErrInvalidCredentials = errors.New("invalid credentials")
var ErrRateLimited = errors.New("rate limited")
var ErrVerificationFailed = errors.New("verification failed")
var ErrMFARequired = errors.New("mfa required")
var ErrMFANotEnrolled = errors.New("mfa not enrolled")
var ErrMFAAlreadyEnabled = errors.New("mfa already enabled")
var ErrInvalidRecoveryCode = errors.New("invalid recovery code")
var ErrBootstrapComplete = errors.New("bootstrap already complete")
var ErrInvalidEmail = errors.New("invalid email address")
var ErrInvalidPassword = errors.New("invalid password")

type Principal struct{ UserID, SessionID string }

type Auditor interface {
	SessionRevoked(context.Context, pgx.Tx, string, string, string) error
	IdentityEvent(context.Context, pgx.Tx, string, string, string, string, string) error
}

type Service struct {
	Audit         Auditor
	EncryptionKey []byte
}

const (
	SessionTokenBytes            = 32
	MaxSessionLifetime           = 8 * time.Hour
	VerificationTokenBytes       = 32
	ChallengeTokenBytes          = 32
	RecoveryCodeBytes            = 16
	Argon2Time                   = 3
	Argon2Memory                 = 64 * 1024
	Argon2Threads                = 4
	Argon2KeyLen                 = 32
	RecentAuthenticationLifetime = 5 * time.Minute
)

const dummyPasswordHash = "$argon2id$v=19$m=65536,t=3,p=4$MDEyMzQ1Njc4OWFiY2RlZg$AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func TokenHash(token string) ([]byte, error) {
	return encodedTokenHash(token, SessionTokenBytes)
}

func encodedTokenHash(token string, size int) ([]byte, error) {
	if len(token) != base64.RawURLEncoding.EncodedLen(size) {
		return nil, ErrUnauthenticated
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(token)
	if err != nil || len(raw) != size {
		return nil, ErrUnauthenticated
	}
	sum := sha256.Sum256(raw)
	return sum[:], nil
}

func CSRFToken(token string) string {
	sum := sha256.Sum256([]byte("schoolos.csrf.v1:" + token))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func generateToken(bytes int) (string, []byte, error) {
	b := make([]byte, bytes)
	if _, err := rand.Read(b); err != nil {
		return "", nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	hash, err := encodedTokenHash(token, bytes)
	if err != nil {
		return "", nil, err
	}
	return token, hash, nil
}

func normalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 || strings.ContainsAny(email, "\r\n") {
		return "", ErrInvalidEmail
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email || !strings.Contains(email, "@") {
		return "", ErrInvalidEmail
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 8 || len(password) > 128 {
		return ErrInvalidPassword
	}
	return nil
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(password), salt, Argon2Time, Argon2Memory, Argon2Threads, Argon2KeyLen)
	encoded := fmt.Sprintf("$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		Argon2Memory, Argon2Time, Argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash))
	return encoded, nil
}

func verifyPassword(password, encodedHash string) bool {
	parts := strings.Split(encodedHash, "$")
	if len(parts) != 6 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	hash := argon2.IDKey([]byte(password), salt, Argon2Time, Argon2Memory, Argon2Threads, Argon2KeyLen)
	return subtle.ConstantTimeCompare(hash, expectedHash) == 1
}

func acceptedTOTPCounter(secret, code string, now time.Time) (int64, bool) {
	if len(code) != 6 {
		return 0, false
	}
	for _, digit := range code {
		if digit < '0' || digit > '9' {
			return 0, false
		}
	}
	const period = 30
	current := now.Unix() / period
	opts := totp.ValidateOpts{
		Period:    period,
		Skew:      1,
		Digits:    otp.DigitsSix,
		Algorithm: otp.AlgorithmSHA256,
	}
	skew := int64(opts.Skew)
	for counter := current - skew; counter <= current+skew; counter++ {
		at := time.Unix(counter*period, 0)
		expected, err := totp.GenerateCodeCustom(secret, at, opts)
		if err == nil && subtle.ConstantTimeCompare([]byte(code), []byte(expected)) == 1 {
			return counter, true
		}
	}
	return 0, false
}

func (s Service) Authenticate(ctx context.Context, tx pgx.Tx, token string, exclusive bool) (Principal, error) {
	hash, err := TokenHash(token)
	if err != nil {
		return Principal{}, err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.token_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return Principal{}, fmt.Errorf("set session context: %w", err)
	}
	var p Principal
	err = tx.QueryRow(ctx, `SELECT id::text,user_id::text FROM identity.sessions WHERE token_hash=$1`, hash).Scan(&p.SessionID, &p.UserID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, fmt.Errorf("find session: %w", err)
	}
	var status string
	if err := tx.QueryRow(ctx, `SELECT status FROM identity.users WHERE id=$1 FOR SHARE`, p.UserID).Scan(&status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Principal{}, ErrUnauthenticated
		}
		return Principal{}, fmt.Errorf("lock principal: %w", err)
	}
	lock := " FOR SHARE"
	if exclusive {
		lock = " FOR UPDATE"
	}
	var expires time.Time
	var revoked *time.Time
	err = tx.QueryRow(ctx, `SELECT expires_at,revoked_at FROM identity.sessions WHERE id=$1 AND token_hash=$2`+lock, p.SessionID, hash).Scan(&expires, &revoked)
	if errors.Is(err, pgx.ErrNoRows) {
		return Principal{}, ErrUnauthenticated
	}
	if err != nil {
		return Principal{}, fmt.Errorf("lock session: %w", err)
	}
	var now time.Time
	if err := tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&now); err != nil {
		return Principal{}, fmt.Errorf("read database clock: %w", err)
	}
	if status != "active" || revoked != nil || !expires.After(now) {
		return Principal{}, ErrUnauthenticated
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.actor_id',$1,true)`, p.UserID); err != nil {
		return Principal{}, fmt.Errorf("set principal context: %w", err)
	}
	return p, nil
}

func (s Service) RequireRecentAuthentication(ctx context.Context, tx pgx.Tx, p Principal, requireMFA bool) error {
	var recent bool
	err := tx.QueryRow(ctx, `WITH database_clock AS (
		SELECT clock_timestamp() AS now
	)
	SELECT s.password_authenticated_at IS NOT NULL
		AND s.password_authenticated_at <= database_clock.now
		AND s.password_authenticated_at > database_clock.now-($3::double precision * interval '1 second')
		AND (
			NOT $4
			OR (
				s.mfa_authenticated_at IS NOT NULL
				AND s.mfa_authenticated_at <= database_clock.now
				AND s.mfa_authenticated_at > database_clock.now-($3::double precision * interval '1 second')
			)
		)
	FROM identity.sessions s
	CROSS JOIN database_clock
	WHERE s.id=$1 AND s.user_id=$2`,
		p.SessionID, p.UserID, RecentAuthenticationLifetime.Seconds(), requireMFA).Scan(&recent)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnauthenticated
	}
	if err != nil {
		return fmt.Errorf("check recent authentication: %w", err)
	}
	if !recent {
		return ErrRecentAuthenticationRequired
	}
	return nil
}

func (s Service) Revoke(ctx context.Context, tx pgx.Tx, p Principal, requestID string) error {
	tag, err := tx.Exec(ctx, `UPDATE identity.sessions SET revoked_at=clock_timestamp() WHERE id=$1 AND user_id=$2 AND revoked_at IS NULL`, p.SessionID, p.UserID)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return nil
	}
	return s.Audit.SessionRevoked(ctx, tx, p.UserID, p.SessionID, requestID)
}

// Signup creates a pending user, password credential, verification token, and enqueues email.
func (s Service) Signup(ctx context.Context, tx pgx.Tx, email, password, requestID string) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return "", err
	}
	if err := validatePassword(password); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, "signup"); err != nil {
		return "", fmt.Errorf("set auth flow: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, email); err != nil {
		return "", fmt.Errorf("set auth email: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, email, "signup", 5, 15*time.Minute); err != nil {
		return "", err
	}
	userID := ""
	err = tx.QueryRow(ctx, `INSERT INTO identity.users(id,status,email) VALUES (gen_random_uuid(),'pending',$1)
		ON CONFLICT (email) WHERE email IS NOT NULL DO NOTHING RETURNING id::text`, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", fmt.Errorf("create user: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", fmt.Errorf("set auth user: %w", err)
	}
	pwHash, err := hashPassword(password)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identity.password_credentials(user_id,password_hash) VALUES ($1,$2)`, userID, pwHash); err != nil {
		return "", fmt.Errorf("create password credential: %w", err)
	}
	verToken, verHash, err := generateToken(VerificationTokenBytes)
	if err != nil {
		return "", fmt.Errorf("generate verification token: %w", err)
	}
	verID := ""
	err = tx.QueryRow(ctx, `INSERT INTO identity.email_verifications(id,user_id,token_hash,expires_at) VALUES (gen_random_uuid(),$1,$2,now()+interval '24 hours') RETURNING id::text`, userID, verHash).Scan(&verID)
	if err != nil {
		return "", fmt.Errorf("create verification: %w", err)
	}
	idempotencyKey := fmt.Sprintf("signup:%s:%s", userID, verID)
	payload := fmt.Sprintf(`{"token":"%s"}`, verToken)
	payloadCiphertext, err := securepayload.Encrypt(s.EncryptionKey, []byte(payload), []byte(idempotencyKey))
	if err != nil {
		return "", fmt.Errorf("encrypt verification payload: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identity.email_outbox(id,user_id,recipient,template,payload_ciphertext,idempotency_key) VALUES (gen_random_uuid(),$1,$2,'identity.email_verification',$3,$4)`, userID, email, payloadCiphertext, idempotencyKey); err != nil {
		return "", fmt.Errorf("enqueue verification email: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.user_registered", userID, requestID, "{}"); err != nil {
		return "", fmt.Errorf("audit registration: %w", err)
	}
	return userID, nil
}

// VerifyEmail consumes a verification token and activates the user.
func (s Service) VerifyEmail(ctx context.Context, tx pgx.Tx, token string, requestID string) error {
	hash, err := encodedTokenHash(token, VerificationTokenBytes)
	if err != nil {
		return ErrVerificationFailed
	}
	if err := s.CheckRateLimit(ctx, tx, token, "verify_email", 5, 15*time.Minute); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.verification_token_hash',$1,true)`, hex.EncodeToString(hash[:])); err != nil {
		return fmt.Errorf("set verification context: %w", err)
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.email_verifications SET consumed_at=clock_timestamp() WHERE token_hash=$1 AND consumed_at IS NULL AND expires_at > clock_timestamp()`, hash)
	if err != nil {
		return fmt.Errorf("consume verification: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrVerificationFailed
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, "verify_email"); err != nil {
		return fmt.Errorf("set auth flow: %w", err)
	}
	var userID string
	err = tx.QueryRow(ctx, `SELECT user_id::text FROM identity.email_verifications WHERE token_hash=$1`, hash[:]).Scan(&userID)
	if err != nil {
		return fmt.Errorf("get user from verification: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return fmt.Errorf("set auth user: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, ""); err != nil {
		return fmt.Errorf("clear auth email: %w", err)
	}
	tag, err = tx.Exec(ctx, `UPDATE identity.users SET status='active',email_verified_at=clock_timestamp() WHERE id=$1 AND status='pending'`, userID)
	if err != nil {
		return fmt.Errorf("activate verified user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrVerificationFailed
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.email_verified", userID, requestID, "{}"); err != nil {
		return fmt.Errorf("audit verification: %w", err)
	}
	return nil
}

// LoginChallenge creates a rate-limited login challenge for a user.
func (s Service) LoginChallenge(ctx context.Context, tx pgx.Tx, email string) (string, error) {
	email, err := normalizeEmail(email)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, "login"); err != nil {
		return "", fmt.Errorf("set auth flow: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, email); err != nil {
		return "", fmt.Errorf("set auth email: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, email, "login", 5, 15*time.Minute); err != nil {
		return "", err
	}
	var userID, pwHash string
	err = tx.QueryRow(ctx, `SELECT u.id::text, pc.password_hash FROM identity.users u JOIN identity.password_credentials pc ON pc.user_id=u.id WHERE u.email=$1 AND u.status='active'`, email).Scan(&userID, &pwHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			challengeToken, _, err := generateToken(ChallengeTokenBytes)
			if err != nil {
				return "", fmt.Errorf("generate login challenge: %w", err)
			}
			return challengeToken, nil
		}
		return "", fmt.Errorf("lookup user: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", fmt.Errorf("set auth user: %w", err)
	}
	challengeToken, challengeHash, err := generateToken(ChallengeTokenBytes)
	if err != nil {
		return "", fmt.Errorf("generate challenge: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identity.login_challenges(id,user_id,token_hash,expires_at) VALUES (gen_random_uuid(),$1,$2,now()+interval '10 minutes')`, userID, challengeHash); err != nil {
		return "", fmt.Errorf("create challenge: %w", err)
	}
	return challengeToken, nil
}

// VerifyPassword validates password within a challenge and creates a session.
func (s Service) VerifyPassword(ctx context.Context, tx pgx.Tx, challengeToken, password, requestID string) (string, bool, bool, error) {
	hash, err := encodedTokenHash(challengeToken, ChallengeTokenBytes)
	if err != nil {
		_ = verifyPassword(password, dummyPasswordHash)
		return "", false, false, ErrInvalidCredentials
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.login_challenge_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return "", false, false, fmt.Errorf("set challenge context: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, challengeToken, "login", 5, 15*time.Minute); err != nil {
		return "", false, false, err
	}
	var userID, pwHash string
	var failedAttempts int
	var mfaRequired bool
	err = tx.QueryRow(ctx, `SELECT user_id::text, failed_attempts, mfa_required FROM identity.login_challenges WHERE token_hash=$1 AND consumed_at IS NULL AND password_verified_at IS NULL AND failed_attempts < 5 AND expires_at > clock_timestamp() FOR UPDATE`, hash).Scan(&userID, &failedAttempts, &mfaRequired)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = verifyPassword(password, dummyPasswordHash)
			return "", false, false, ErrInvalidCredentials
		}
		return "", false, false, fmt.Errorf("get challenge: %w", err)
	}
	err = tx.QueryRow(ctx, `SELECT password_hash FROM identity.password_credentials WHERE user_id=$1`, userID).Scan(&pwHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			_ = verifyPassword(password, dummyPasswordHash)
			return "", false, false, ErrInvalidCredentials
		}
		return "", false, false, fmt.Errorf("get password hash: %w", err)
	}
	if !verifyPassword(password, pwHash) {
		if _, err := tx.Exec(ctx, `UPDATE identity.login_challenges SET failed_attempts=failed_attempts+1 WHERE token_hash=$1 AND failed_attempts < 5`, hash); err != nil {
			return "", false, false, fmt.Errorf("record password failure: %w", err)
		}
		return "", false, false, ErrInvalidCredentials
	}
	currentMFA := false
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM identity.totp_secrets WHERE user_id=$1)`, userID).Scan(&currentMFA)
	if err != nil {
		return "", false, false, fmt.Errorf("check mfa: %w", err)
	}
	hasMFA := mfaRequired || currentMFA
	enrollmentRequired := mfaRequired && !currentMFA
	if hasMFA {
		tag, err := tx.Exec(ctx, `UPDATE identity.login_challenges SET password_verified_at=clock_timestamp() WHERE token_hash=$1 AND consumed_at IS NULL AND password_verified_at IS NULL`, hash)
		if err != nil {
			return "", false, false, fmt.Errorf("mark password challenge verified: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return "", false, false, ErrInvalidCredentials
		}
		return "", true, enrollmentRequired, nil
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.login_challenges
		SET password_verified_at=clock_timestamp(),consumed_at=clock_timestamp()
		WHERE token_hash=$1 AND consumed_at IS NULL
		  AND password_verified_at IS NULL AND failed_attempts < 5
		  AND expires_at > clock_timestamp()`, hash)
	if err != nil {
		return "", false, false, fmt.Errorf("complete password challenge: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return "", false, false, ErrInvalidCredentials
	}
	sessionToken, err := s.CreateSession(ctx, tx, userID, requestID)
	if err != nil {
		return "", false, false, fmt.Errorf("create password session: %w", err)
	}
	return sessionToken, false, false, nil
}

// VerifyTOTP consumes a password-verified challenge and creates a session only
// after its TOTP code has been accepted.
func (s Service) VerifyTOTP(ctx context.Context, tx pgx.Tx, challengeToken, code, requestID string) (string, error) {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, "totp"); err != nil {
		return "", fmt.Errorf("set auth flow: %w", err)
	}
	hash, err := encodedTokenHash(challengeToken, ChallengeTokenBytes)
	if err != nil {
		return "", ErrInvalidCredentials
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.login_challenge_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return "", fmt.Errorf("set challenge context: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, challengeToken, "totp", 5, 15*time.Minute); err != nil {
		return "", err
	}
	var userID string
	var failedAttempts int
	err = tx.QueryRow(ctx, `SELECT user_id::text,failed_attempts FROM identity.login_challenges WHERE token_hash=$1 AND mfa_required AND consumed_at IS NULL AND password_verified_at IS NOT NULL AND failed_attempts < 5 AND expires_at > clock_timestamp() FOR UPDATE`, hash).Scan(&userID, &failedAttempts)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrInvalidCredentials
		}
		return "", fmt.Errorf("get pending mfa challenge: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", fmt.Errorf("set auth user: %w", err)
	}
	var secretCiphertext []byte
	var lastAcceptedCounter int64
	err = tx.QueryRow(ctx, `SELECT secret_ciphertext,last_accepted_counter FROM identity.totp_secrets WHERE user_id=$1`, userID).Scan(&secretCiphertext, &lastAcceptedCounter)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrMFANotEnrolled
		}
		return "", fmt.Errorf("get totp secret: %w", err)
	}
	secret, err := securepayload.Decrypt(s.EncryptionKey, secretCiphertext, []byte("totp:"+userID))
	if err != nil {
		return "", fmt.Errorf("decrypt totp secret: %w", err)
	}
	counter, valid := acceptedTOTPCounter(string(secret), code, time.Now())
	if !valid {
		if _, err := tx.Exec(ctx, `UPDATE identity.login_challenges SET failed_attempts=failed_attempts+1 WHERE token_hash=$1 AND failed_attempts < 5`, hash); err != nil {
			return "", fmt.Errorf("record totp failure: %w", err)
		}
		return "", ErrInvalidCredentials
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.totp_secrets SET last_accepted_counter=$2 WHERE user_id=$1 AND last_accepted_counter=$3 AND last_accepted_counter < $2`, userID, counter, lastAcceptedCounter)
	if err != nil {
		return "", fmt.Errorf("update totp counter: %w", err)
	}
	if tag.RowsAffected() == 0 {
		if _, err := tx.Exec(ctx, `UPDATE identity.login_challenges SET failed_attempts=failed_attempts+1 WHERE token_hash=$1 AND failed_attempts < 5`, hash); err != nil {
			return "", fmt.Errorf("record replayed totp: %w", err)
		}
		return "", ErrInvalidCredentials
	}
	tag, err = tx.Exec(ctx, `UPDATE identity.login_challenges SET mfa_verified_at=clock_timestamp() WHERE token_hash=$1 AND consumed_at IS NULL AND password_verified_at IS NOT NULL AND mfa_required AND mfa_verified_at IS NULL`, hash)
	if err != nil {
		return "", fmt.Errorf("mark mfa challenge verified: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrInvalidCredentials
	}
	tag, err = tx.Exec(ctx, `UPDATE identity.login_challenges SET consumed_at=clock_timestamp() WHERE token_hash=$1 AND consumed_at IS NULL AND password_verified_at IS NOT NULL AND mfa_verified_at IS NOT NULL`, hash)
	if err != nil {
		return "", fmt.Errorf("consume mfa challenge: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return "", ErrInvalidCredentials
	}
	sessionToken, err := s.CreateSession(ctx, tx, userID, requestID)
	if err != nil {
		return "", fmt.Errorf("create mfa session: %w", err)
	}
	return sessionToken, nil
}

// EnrollMFA initiates TOTP enrollment (returns secret and QR code data).
func (s Service) EnrollMFA(ctx context.Context, tx pgx.Tx, userID string) (string, string, error) {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", "", fmt.Errorf("set auth user: %w", err)
	}
	var exists bool
	err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM identity.totp_secrets WHERE user_id=$1)`, userID).Scan(&exists)
	if err != nil {
		return "", "", fmt.Errorf("check mfa: %w", err)
	}
	if exists {
		return "", "", ErrMFAAlreadyEnabled
	}
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "SchoolOS",
		AccountName: userID,
		Algorithm:   otp.AlgorithmSHA256,
		Digits:      6,
		Period:      30,
	})
	if err != nil {
		return "", "", fmt.Errorf("generate totp: %w", err)
	}
	secretCiphertext, err := securepayload.Encrypt(s.EncryptionKey, []byte(key.Secret()), []byte("totp:"+userID))
	if err != nil {
		return "", "", fmt.Errorf("encrypt totp secret: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM identity.totp_enrollments WHERE user_id=$1`, userID); err != nil {
		return "", "", fmt.Errorf("replace pending TOTP enrollment: %w", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO identity.totp_enrollments(user_id,secret_ciphertext,expires_at) VALUES ($1,$2,now()+interval '10 minutes')`, userID, secretCiphertext); err != nil {
		return "", "", fmt.Errorf("create enrollment: %w", err)
	}
	return key.Secret(), key.URL(), nil
}

// BeginRequiredMFAEnrollment starts enrollment for a password-verified,
// MFA-required login challenge. It deliberately does not create a session.
func (s Service) BeginRequiredMFAEnrollment(ctx context.Context, tx pgx.Tx, challengeToken string) (string, string, error) {
	if err := s.CheckRateLimit(ctx, tx, challengeToken, "totp", 5, 15*time.Minute); err != nil {
		return "", "", err
	}
	userID, hash, err := s.requiredMFAChallenge(ctx, tx, challengeToken)
	if err != nil {
		return "", "", err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.login_challenge_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return "", "", fmt.Errorf("set login challenge context: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", "", fmt.Errorf("set enrollment user: %w", err)
	}
	return s.EnrollMFA(ctx, tx, userID)
}

// CompleteRequiredMFAEnrollment confirms the pending factor and consumes the
// login challenge before a full session can be issued.
func (s Service) CompleteRequiredMFAEnrollment(ctx context.Context, tx pgx.Tx, challengeToken, code, requestID string) (string, error) {
	if err := s.CheckRateLimit(ctx, tx, challengeToken, "totp", 5, 15*time.Minute); err != nil {
		return "", err
	}
	userID, hash, err := s.requiredMFAChallenge(ctx, tx, challengeToken)
	if err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.login_challenge_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return "", fmt.Errorf("set login challenge context: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return "", fmt.Errorf("set enrollment user: %w", err)
	}
	if err := s.confirmMFASecret(ctx, tx, userID, code); err != nil {
		if errors.Is(err, ErrInvalidCredentials) {
			if _, updateErr := tx.Exec(ctx, `UPDATE identity.login_challenges SET failed_attempts=failed_attempts+1 WHERE token_hash=$1 AND failed_attempts < 5`, hash); updateErr != nil {
				return "", fmt.Errorf("record MFA enrollment failure: %w", updateErr)
			}
		}
		return "", err
	}
	tag, err := tx.Exec(ctx, `UPDATE identity.login_challenges
		SET mfa_verified_at=clock_timestamp(),consumed_at=clock_timestamp()
		WHERE token_hash=$1 AND mfa_required AND password_verified_at IS NOT NULL
		  AND mfa_verified_at IS NULL AND consumed_at IS NULL AND expires_at > clock_timestamp()`, hash)
	if err != nil {
		return "", fmt.Errorf("complete MFA challenge: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return "", ErrInvalidCredentials
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.mfa_enabled", userID, requestID, "{}"); err != nil {
		return "", fmt.Errorf("audit MFA enable: %w", err)
	}
	return s.CreateSession(ctx, tx, userID, requestID)
}

func (s Service) requiredMFAChallenge(ctx context.Context, tx pgx.Tx, challengeToken string) (string, []byte, error) {
	hash, err := encodedTokenHash(challengeToken, ChallengeTokenBytes)
	if err != nil {
		return "", nil, ErrInvalidCredentials
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.login_challenge_hash',$1,true)`, hex.EncodeToString(hash)); err != nil {
		return "", nil, fmt.Errorf("set login challenge context: %w", err)
	}
	var userID string
	err = tx.QueryRow(ctx, `SELECT c.user_id::text FROM identity.login_challenges c
		JOIN identity.users u ON u.id=c.user_id
		WHERE c.token_hash=$1 AND c.mfa_required AND c.password_verified_at IS NOT NULL
		  AND c.mfa_verified_at IS NULL AND c.consumed_at IS NULL
		  AND c.failed_attempts < 5 AND c.expires_at > clock_timestamp()
		  AND u.status='active' FOR UPDATE OF c`, hash).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, fmt.Errorf("load MFA enrollment challenge: %w", err)
	}
	return userID, hash, nil
}

// ConfirmMFA completes TOTP enrollment after user verifies a code.
func (s Service) ConfirmMFA(ctx context.Context, tx pgx.Tx, userID, code, requestID string) error {
	if err := s.confirmMFASecret(ctx, tx, userID, code); err != nil {
		return err
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.mfa_enabled", userID, requestID, "{}"); err != nil {
		return fmt.Errorf("audit mfa enable: %w", err)
	}
	return nil
}

func (s Service) confirmMFASecret(ctx context.Context, tx pgx.Tx, userID, code string) error {
	var secretCiphertext []byte
	err := tx.QueryRow(ctx, `SELECT secret_ciphertext FROM identity.totp_enrollments WHERE user_id=$1 AND expires_at > clock_timestamp()`, userID).Scan(&secretCiphertext)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrMFANotEnrolled
		}
		return fmt.Errorf("get enrollment: %w", err)
	}
	secret, err := securepayload.Decrypt(s.EncryptionKey, secretCiphertext, []byte("totp:"+userID))
	if err != nil {
		return fmt.Errorf("decrypt enrollment secret: %w", err)
	}
	counter, valid := acceptedTOTPCounter(string(secret), code, time.Now())
	if !valid {
		return ErrInvalidCredentials
	}
	tag, err := tx.Exec(ctx, `INSERT INTO identity.totp_secrets(user_id,secret_ciphertext,last_accepted_counter) VALUES ($1,$2,$3) ON CONFLICT (user_id) DO NOTHING`, userID, secretCiphertext, counter)
	if err != nil {
		return fmt.Errorf("save totp secret: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMFAAlreadyEnabled
	}
	if _, err := tx.Exec(ctx, `DELETE FROM identity.totp_enrollments WHERE user_id=$1`, userID); err != nil {
		return fmt.Errorf("remove enrollment: %w", err)
	}
	return nil
}

// DisableMFA removes TOTP secret.
func (s Service) DisableMFA(ctx context.Context, tx pgx.Tx, userID, requestID string) error {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return fmt.Errorf("set auth user: %w", err)
	}
	tag, err := tx.Exec(ctx, `DELETE FROM identity.totp_secrets WHERE user_id=$1`, userID)
	if err != nil {
		return fmt.Errorf("delete totp: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrMFANotEnrolled
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.mfa_disabled", userID, requestID, "{}"); err != nil {
		return fmt.Errorf("audit mfa disable: %w", err)
	}
	return nil
}

// GenerateRecoveryCodes creates a set of single-use recovery codes.
func (s Service) GenerateRecoveryCodes(ctx context.Context, tx pgx.Tx, userID, requestID string) ([]string, error) {
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return nil, fmt.Errorf("set auth user: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM identity.recovery_codes WHERE user_id=$1`, userID); err != nil {
		return nil, fmt.Errorf("clear old recovery codes: %w", err)
	}
	codes := make([]string, 10)
	for i := range codes {
		b := make([]byte, RecoveryCodeBytes)
		if _, err := rand.Read(b); err != nil {
			return nil, fmt.Errorf("generate recovery code: %w", err)
		}
		codes[i] = base64.RawURLEncoding.EncodeToString(b)
		hash, err := encodedTokenHash(codes[i], RecoveryCodeBytes)
		if err != nil {
			return nil, fmt.Errorf("hash recovery code: %w", err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO identity.recovery_codes(id,user_id,code_hash) VALUES (gen_random_uuid(),$1,$2)`, userID, hash); err != nil {
			return nil, fmt.Errorf("insert recovery code: %w", err)
		}
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.recovery_codes_generated", userID, requestID, fmt.Sprintf(`{"count":%d}`, len(codes))); err != nil {
		return nil, fmt.Errorf("audit recovery codes: %w", err)
	}
	return codes, nil
}

// RecoverAccount validates a recovery code and resets password.
func (s Service) RecoverAccount(ctx context.Context, tx pgx.Tx, email, recoveryCode, newPassword, requestID string) error {
	email, err := normalizeEmail(email)
	if err != nil {
		return ErrInvalidCredentials
	}
	if err := validatePassword(newPassword); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, "recovery"); err != nil {
		return fmt.Errorf("set auth flow: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_email',$1,true)`, email); err != nil {
		return fmt.Errorf("set auth email: %w", err)
	}
	if err := s.CheckRateLimit(ctx, tx, email, "recovery", 5, 15*time.Minute); err != nil {
		return err
	}
	var userID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM identity.users WHERE email=$1 AND status='active'`, email).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidCredentials
		}
		return fmt.Errorf("lookup user: %w", err)
	}
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_user_id',$1,true)`, userID); err != nil {
		return fmt.Errorf("set auth user: %w", err)
	}
	hash, err := encodedTokenHash(recoveryCode, RecoveryCodeBytes)
	if err != nil {
		return ErrInvalidRecoveryCode
	}
	var codeID string
	err = tx.QueryRow(ctx, `SELECT id::text FROM identity.recovery_codes WHERE user_id=$1 AND code_hash=$2 AND consumed_at IS NULL`, userID, hash).Scan(&codeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrInvalidRecoveryCode
		}
		return fmt.Errorf("get recovery code: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE identity.recovery_codes SET consumed_at=clock_timestamp() WHERE id=$1`, codeID); err != nil {
		return fmt.Errorf("consume recovery code: %w", err)
	}
	pwHash, err := hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE identity.password_credentials SET password_hash=$1, updated_at=now() WHERE user_id=$2`, pwHash, userID); err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	if _, err := tx.Exec(ctx, `DELETE FROM identity.recovery_codes WHERE user_id=$1`, userID); err != nil {
		return fmt.Errorf("clear remaining recovery codes: %w", err)
	}
	if err := s.RevokeAllSessions(ctx, tx, userID, ""); err != nil {
		return fmt.Errorf("revoke sessions after recovery: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.password_reset", userID, requestID, "{}"); err != nil {
		return fmt.Errorf("audit recovery: %w", err)
	}
	return nil
}

// CreateSession issues a new session token for an authenticated user.
func (s Service) CreateSession(ctx context.Context, tx pgx.Tx, userID, requestID string) (string, error) {
	sessionToken, sessionHash, err := generateToken(SessionTokenBytes)
	if err != nil {
		return "", fmt.Errorf("generate session: %w", err)
	}
	var passwordAuthenticatedAt time.Time
	var mfaAuthenticatedAt *time.Time
	err = tx.QueryRow(ctx, `SELECT password_verified_at,mfa_verified_at
		FROM identity.login_challenges
		WHERE encode(token_hash,'hex')=current_setting('app.login_challenge_hash',true)
		  AND user_id=$1 AND consumed_at IS NOT NULL
		  AND password_verified_at IS NOT NULL`, userID).
		Scan(&passwordAuthenticatedAt, &mfaAuthenticatedAt)
	if err != nil {
		return "", fmt.Errorf("load verified challenge for session: %w", err)
	}
	_, err = tx.Exec(ctx, `INSERT INTO identity.sessions
		(id,user_id,token_hash,expires_at,password_authenticated_at,mfa_authenticated_at)
		VALUES (gen_random_uuid(),$1,$2,now()+($3 * interval '1 second'),$4,$5)`,
		userID, sessionHash, int64(MaxSessionLifetime.Seconds()), passwordAuthenticatedAt, mfaAuthenticatedAt)
	if err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.session_created", userID, requestID,
		fmt.Sprintf(`{"mfa":%v}`, mfaAuthenticatedAt != nil)); err != nil {
		return "", fmt.Errorf("audit session: %w", err)
	}
	return sessionToken, nil
}

// RevokeAllSessions revokes all sessions for a user.
func (s Service) RevokeAllSessions(ctx context.Context, tx pgx.Tx, userID, requestID string) error {
	if _, err := tx.Exec(ctx, `UPDATE identity.sessions SET revoked_at=clock_timestamp() WHERE user_id=$1 AND revoked_at IS NULL`, userID); err != nil {
		return fmt.Errorf("revoke sessions: %w", err)
	}
	return nil
}

// CheckRateLimit checks and increments rate limit for an action/key.
func (s Service) CheckRateLimit(ctx context.Context, tx pgx.Tx, key, action string, maxAttempts int, window time.Duration) error {
	if maxAttempts < 1 || window < time.Millisecond {
		return errors.New("invalid rate limit configuration")
	}
	hash := sha256.Sum256([]byte(key))
	var blocked bool
	err := tx.QueryRow(ctx, `INSERT INTO identity.auth_rate_limits(key_hash,action,window_started_at,attempts)
		VALUES ($1,$2,clock_timestamp(),1)
		ON CONFLICT (key_hash,action) DO UPDATE SET
			attempts=CASE
				WHEN identity.auth_rate_limits.blocked_until > clock_timestamp()
					THEN identity.auth_rate_limits.attempts
				WHEN identity.auth_rate_limits.window_started_at <=
					clock_timestamp()-($3::double precision * interval '1 millisecond')
					THEN 1
				WHEN identity.auth_rate_limits.attempts >= $4
					THEN identity.auth_rate_limits.attempts
				ELSE identity.auth_rate_limits.attempts+1
			END,
			window_started_at=CASE
				WHEN identity.auth_rate_limits.blocked_until > clock_timestamp()
					THEN identity.auth_rate_limits.window_started_at
				WHEN identity.auth_rate_limits.window_started_at <=
					clock_timestamp()-($3::double precision * interval '1 millisecond')
					THEN clock_timestamp()
				ELSE identity.auth_rate_limits.window_started_at
			END,
			blocked_until=CASE
				WHEN identity.auth_rate_limits.blocked_until > clock_timestamp()
					THEN identity.auth_rate_limits.blocked_until
				WHEN identity.auth_rate_limits.window_started_at <=
					clock_timestamp()-($3::double precision * interval '1 millisecond')
					THEN NULL
				WHEN identity.auth_rate_limits.attempts >= $4
					THEN clock_timestamp()+interval '15 minutes'
				ELSE NULL
			END
		RETURNING COALESCE(blocked_until > clock_timestamp(),false)`,
		hash[:], action, window.Milliseconds(), maxAttempts).Scan(&blocked)
	if err != nil {
		return fmt.Errorf("update authentication rate limit: %w", err)
	}
	if blocked {
		return ErrRateLimited
	}
	return nil
}

// BootstrapOperator creates the first platform operator if not already done.
func (s Service) BootstrapOperator(ctx context.Context, tx pgx.Tx, email, password, requestID string) (string, error) {
	var completed bool
	err := tx.QueryRow(ctx, `SELECT completed_at IS NOT NULL FROM identity.bootstrap_state`).Scan(&completed)
	if err != nil {
		return "", fmt.Errorf("check bootstrap: %w", err)
	}
	if completed {
		return "", ErrBootstrapComplete
	}
	userID, err := s.Signup(ctx, tx, email, password, requestID)
	if err != nil {
		return "", fmt.Errorf("signup operator: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE identity.users SET status='active', email_verified_at=now() WHERE id=$1`, userID); err != nil {
		return "", fmt.Errorf("activate operator: %w", err)
	}
	if _, err := tx.Exec(ctx, `UPDATE identity.bootstrap_state SET completed_at=now(), user_id=$1`, userID); err != nil {
		return "", fmt.Errorf("mark bootstrap complete: %w", err)
	}
	if err := s.Audit.IdentityEvent(ctx, tx, userID, "identity.admin_bootstrapped", userID, requestID, "{}"); err != nil {
		return "", fmt.Errorf("audit bootstrap: %w", err)
	}
	return userID, nil
}
