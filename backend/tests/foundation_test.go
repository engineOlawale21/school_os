//go:build integration

package tests

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"
	"schoolos.local/backend/internal/app"
	"schoolos.local/backend/internal/modules/authorization"
	"schoolos.local/backend/internal/modules/identity"
	"schoolos.local/backend/internal/modules/tenancy"
	"schoolos.local/backend/internal/platform/db"
	"schoolos.local/backend/internal/platform/identifier"
	"schoolos.local/backend/internal/platform/migrate"
)

const userA = "10000000-0000-0000-0000-000000000001"
const userB = "10000000-0000-0000-0000-000000000002"
const schoolA = "20000000-0000-0000-0000-000000000001"
const schoolB = "20000000-0000-0000-0000-000000000002"
const schoolC = "20000000-0000-0000-0000-000000000003"
const sessionA = "30000000-0000-0000-0000-000000000001"
const sessionB = "30000000-0000-0000-0000-000000000002"

var tokenA = base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32))
var tokenB = base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{2}, 32))

func TestFoundation(t *testing.T) {
	ctx := context.Background()
	adminURL := os.Getenv("TEST_ADMIN_DATABASE_URL")
	runtimeURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" || runtimeURL == "" {
		t.Fatal("integration tests require TEST_ADMIN_DATABASE_URL and TEST_DATABASE_URL; no silent skip")
	}
	cfg, err := pgx.ParseConfig(adminURL)
	must(t, err)
	if !strings.HasSuffix(cfg.Database, "_test") {
		t.Fatal("destructive tests require _test database")
	}
	runtimeCfg, err := pgx.ParseConfig(runtimeURL)
	must(t, err)
	if runtimeCfg.Database != cfg.Database || runtimeCfg.Host != cfg.Host || runtimeCfg.Port != cfg.Port {
		t.Fatal("test connections must target the same disposable database")
	}
	admin, err := pgxpool.New(ctx, adminURL)
	must(t, err)
	defer admin.Close()
	must(t, migrate.Run(ctx, adminURL, "up"))
	must(t, migrate.Run(ctx, adminURL, "up"))
	pool, err := db.Open(ctx, runtimeURL)
	must(t, err)
	defer pool.Close()
	service := app.NewService(pool)
	reset := func(t *testing.T) {
		t.Helper()
		_, err := admin.Exec(ctx, `TRUNCATE audit.identity_events,audit.events,
            identity.bootstrap_state,identity.invitations,identity.auth_rate_limits,identity.email_outbox,
            identity.recovery_codes,identity.totp_enrollments,identity.totp_secrets,
            identity.login_challenges,identity.email_verifications,identity.password_credentials,
            identity.platform_operators,tenancy.membership_role_assignments,
            authz.role_permissions,authz.school_roles,
            tenancy.memberships,tenancy.schools,identity.sessions,identity.users`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO identity.bootstrap_state(singleton) VALUES (true)`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO identity.users(id,status) VALUES ($1,'active'),($2,'active')`, userA, userB)
		must(t, err)
		for _, s := range []string{schoolA, schoolB, schoolC} {
			_, err = admin.Exec(ctx, `INSERT INTO tenancy.schools(id,display_name,timezone,status) VALUES ($1,'Example School','Africa/Lagos','active')`, s)
			must(t, err)
		}
		_, err = admin.Exec(ctx, `INSERT INTO authz.school_roles
            (id,school_id,role_key,display_name,is_system,mfa_required)
            SELECT gen_random_uuid(),s.id,r.role_key,r.display_name,true,r.mfa_required
            FROM tenancy.schools s
            CROSS JOIN (VALUES
                ('school_admin','School administrator',true),
                ('academic_officer','Academic officer',true),
                ('teacher','Teacher',true),
                ('finance_officer','Finance officer',true),
                ('gate_officer','Gate officer',false),
                ('student','Student',true),
                ('guardian','Guardian',true),
                ('safeguarding_moderator','Safeguarding moderator',true)
            ) AS r(role_key,display_name,mfa_required)`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO authz.role_permissions
            (school_id,role_id,permission_key)
            SELECT r.school_id,r.id,p.permission_key
            FROM authz.school_roles r
            CROSS JOIN (VALUES ('school.profile.read')) AS p(permission_key)`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO authz.role_permissions
            (school_id,role_id,permission_key)
            SELECT r.school_id,r.id,'school.roles.read'
            FROM authz.school_roles r
            WHERE r.role_key='school_admin'`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO authz.role_permissions
            (school_id,role_id,permission_key)
            SELECT r.school_id,r.id,p.permission_key
            FROM authz.school_roles r
            CROSS JOIN (VALUES
                ('school.membership.invite'),('school.membership.manage'),
                ('school.roles.manage'),('school.roles.assign')
            ) AS p(permission_key)
            WHERE r.role_key='school_admin'`)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO tenancy.memberships(school_id,user_id,role,status) VALUES ($1,$2,'teacher','active'),($3,$4,'guardian','active'),($5,$2,'teacher','active')`, schoolA, userA, schoolB, userB, schoolC)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO tenancy.membership_role_assignments
            (id,school_id,user_id,role_id)
            SELECT gen_random_uuid(),m.school_id,m.user_id,r.id
            FROM tenancy.memberships m
            JOIN authz.school_roles r
              ON r.school_id=m.school_id AND r.role_key=m.role`)
		must(t, err)
		for i, token := range []string{tokenA, tokenB} {
			hash, err := identity.TokenHash(token)
			must(t, err)
			_, err = admin.Exec(ctx, `INSERT INTO identity.sessions(id,user_id,token_hash,expires_at) VALUES ($1,$2,$3,now()+interval '1 hour')`, []string{sessionA, sessionB}[i], []string{userA, userB}[i], hash)
			must(t, err)
		}
	}
	t.Run("identity schema security and MFA challenge state", func(t *testing.T) {
		reset(t)
		var version int
		must(t, admin.QueryRow(ctx, `SELECT version FROM platform.schema_version`).Scan(&version))
		if version != 12 {
			t.Fatalf("schema version = %d, want 12", version)
		}
		var forcedTables int
		must(t, admin.QueryRow(ctx, `SELECT count(*)
            FROM unnest(ARRAY[
                'identity.password_credentials','identity.email_verifications',
                'identity.login_challenges','identity.totp_secrets',
                'identity.totp_enrollments','identity.recovery_codes',
                'identity.email_outbox','identity.auth_rate_limits',
                'identity.bootstrap_state','audit.identity_events',
                'identity.platform_operators','authz.permission_catalog',
                'authz.school_roles','authz.role_permissions',
                'tenancy.membership_role_assignments','identity.invitations'
            ]) AS target(name)
            JOIN pg_class c ON c.oid = to_regclass(target.name)
            WHERE c.relrowsecurity AND c.relforcerowsecurity`).Scan(&forcedTables))
		if forcedTables != 16 {
			t.Fatalf("forced-RLS tables = %d, want 16", forcedTables)
		}
		var canReadOutbox, canUpdateOutbox, canInsertOutbox, canReadBootstrap bool
		must(t, admin.QueryRow(ctx, `SELECT
            has_table_privilege($1,'identity.email_outbox','SELECT'),
            has_table_privilege($1,'identity.email_outbox','UPDATE'),
            has_table_privilege($1,'identity.email_outbox','INSERT'),
            has_table_privilege($1,'identity.bootstrap_state','SELECT')`, runtimeCfg.User).
			Scan(&canReadOutbox, &canUpdateOutbox, &canInsertOutbox, &canReadBootstrap))
		if canReadOutbox || canUpdateOutbox || !canInsertOutbox || canReadBootstrap {
			t.Fatalf("runtime privileges: outbox SELECT=%v UPDATE=%v INSERT=%v bootstrap SELECT=%v",
				canReadOutbox, canUpdateOutbox, canInsertOutbox, canReadBootstrap)
		}
		var hasClaimIndex bool
		must(t, admin.QueryRow(ctx, `SELECT EXISTS(
            SELECT 1 FROM pg_indexes
            WHERE schemaname='identity' AND indexname='email_outbox_claim_idx'
        )`).Scan(&hasClaimIndex))
		if !hasClaimIndex {
			t.Fatal("email outbox claim index is missing")
		}
		if _, err := pool.Exec(ctx, `SELECT id FROM identity.email_outbox LIMIT 1`); err == nil {
			t.Fatal("runtime role unexpectedly read email outbox")
		}
		if _, err := pool.Exec(ctx, `UPDATE identity.email_outbox SET status='failed'`); err == nil {
			t.Fatal("runtime role unexpectedly updated email outbox")
		}

		runtimeTx, err := pool.Begin(ctx)
		must(t, err)
		defer runtimeTx.Rollback(ctx)
		_, err = runtimeTx.Exec(ctx, `SELECT set_config('app.auth_flow','login',true),
            set_config('app.auth_user_id',$1,true)`, userB)
		must(t, err)
		_, err = runtimeTx.Exec(ctx, `INSERT INTO identity.login_challenges(id,user_id,token_hash,expires_at)
            VALUES ('40000000-0000-0000-0000-000000000002',$1,
                decode(repeat('02',32),'hex'),clock_timestamp()+interval '10 minutes')`, userB)
		must(t, err)
		var mfaRequired bool
		must(t, runtimeTx.QueryRow(ctx, `SELECT mfa_required FROM identity.login_challenges
            WHERE id='40000000-0000-0000-0000-000000000002'`).Scan(&mfaRequired))
		if !mfaRequired {
			t.Fatal("challenge did not require MFA for a guardian role without an enrolled factor")
		}
		_, err = admin.Exec(ctx, `UPDATE tenancy.membership_role_assignments a
            SET role_id=r.id
            FROM authz.school_roles r
            WHERE a.school_id=r.school_id AND r.role_key='gate_officer'
              AND a.user_id=$1 AND a.school_id=$2`, userB, schoolB)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO identity.login_challenges(id,user_id,token_hash,expires_at)
            VALUES ('40000000-0000-0000-0000-000000000003',$1,
                decode(repeat('03',32),'hex'),clock_timestamp()+interval '10 minutes')`, userB)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT mfa_required FROM identity.login_challenges
            WHERE id='40000000-0000-0000-0000-000000000003'`).Scan(&mfaRequired))
		if mfaRequired {
			t.Fatal("challenge required mandatory MFA for gate_officer without an MFA permission")
		}

		_, err = admin.Exec(ctx, `INSERT INTO identity.totp_secrets(user_id,secret_ciphertext)
            VALUES ($1,$2)`, userA, []byte("12345678901234567890123456789012"))
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO identity.login_challenges(id,user_id,token_hash,expires_at)
            VALUES ('40000000-0000-0000-0000-000000000001',$1,
                decode(repeat('01',32),'hex'),clock_timestamp()+interval '10 minutes')`, userA)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT mfa_required FROM identity.login_challenges
            WHERE id='40000000-0000-0000-0000-000000000001'`).Scan(&mfaRequired))
		if !mfaRequired {
			t.Fatal("challenge did not snapshot enrolled MFA")
		}
		if _, err := admin.Exec(ctx, `UPDATE identity.login_challenges
            SET consumed_at=clock_timestamp()
            WHERE id='40000000-0000-0000-0000-000000000001'`); err == nil {
			t.Fatal("MFA challenge was consumed before password verification")
		}
		_, err = admin.Exec(ctx, `UPDATE identity.login_challenges
            SET password_verified_at=clock_timestamp()
            WHERE id='40000000-0000-0000-0000-000000000001'`)
		must(t, err)
		if _, err := admin.Exec(ctx, `UPDATE identity.login_challenges
            SET consumed_at=clock_timestamp()
            WHERE id='40000000-0000-0000-0000-000000000001'`); err == nil {
			t.Fatal("MFA challenge was consumed before TOTP verification")
		}
		_, err = admin.Exec(ctx, `UPDATE identity.login_challenges
            SET mfa_verified_at=clock_timestamp()
            WHERE id='40000000-0000-0000-0000-000000000001'`)
		must(t, err)
		_, err = admin.Exec(ctx, `UPDATE identity.login_challenges
            SET consumed_at=clock_timestamp()
            WHERE id='40000000-0000-0000-0000-000000000001'`)
		must(t, err)
		if _, err := admin.Exec(ctx, `UPDATE identity.login_challenges SET failed_attempts=11
            WHERE id='40000000-0000-0000-0000-000000000001'`); err == nil {
			t.Fatal("challenge accepted an unbounded failed-attempt count")
		}
	})
	t.Run("signup verification login and MFA state machine", func(t *testing.T) {
		reset(t)
		encryptionKey := bytes.Repeat([]byte{0x5a}, 32)
		authService := app.NewServiceWithIdentityEncryptionKey(pool, encryptionKey)
		email := "auth.integration@example.test"
		password := "correct horse battery staple"
		userID, err := authService.Signup(ctx, " Auth.Integration@Example.Test ", password, "integration-signup")
		must(t, err)
		if userID == "" {
			t.Fatal("signup did not return the new user ID")
		}

		duplicateID, err := authService.Signup(ctx, email, password, "integration-duplicate-signup")
		must(t, err)
		if duplicateID != "" {
			t.Fatal("duplicate signup returned an account identifier")
		}
		var outboxCount int
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.email_outbox WHERE user_id=$1`, userID).Scan(&outboxCount))
		if outboxCount != 1 {
			t.Fatalf("verification outbox messages = %d, want 1", outboxCount)
		}

		var recipient, idempotencyKey string
		var ciphertext []byte
		must(t, admin.QueryRow(ctx, `SELECT recipient,idempotency_key,payload_ciphertext
            FROM identity.email_outbox WHERE user_id=$1`, userID).Scan(&recipient, &idempotencyKey, &ciphertext))
		if recipient != email || bytes.Contains(ciphertext, []byte(password)) {
			t.Fatal("verification outbox recipient or payload is unsafe")
		}
		message, err := identity.BuildVerificationEmail(encryptionKey, ciphertext, idempotencyKey, recipient, "http://127.0.0.1:4173")
		must(t, err)
		var verificationToken string
		for _, line := range strings.Split(string(message), "\r\n") {
			if strings.Contains(line, "/verify-email?token=") {
				link, err := url.Parse(strings.TrimSpace(line))
				must(t, err)
				verificationToken = link.Query().Get("token")
				break
			}
		}
		if verificationToken == "" {
			t.Fatal("verification email did not contain a token link")
		}

		pendingChallenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		if _, _, _, err := authService.VerifyPassword(ctx, pendingChallenge, password, "pending-login"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("unverified account login error = %v, want invalid credentials", err)
		}
		must(t, authService.VerifyEmail(ctx, verificationToken, "integration-verification"))
		if err := authService.VerifyEmail(ctx, verificationToken, "integration-verification-replay"); !errors.Is(err, identity.ErrVerificationFailed) {
			t.Fatalf("verification replay error = %v, want verification failure", err)
		}
		var status string
		var verifiedAt *time.Time
		must(t, admin.QueryRow(ctx, `SELECT status,email_verified_at FROM identity.users WHERE id=$1`, userID).Scan(&status, &verifiedAt))
		if status != "active" || verifiedAt == nil {
			t.Fatalf("verified account state = %s/%v", status, verifiedAt)
		}

		_, err = admin.Exec(ctx, `INSERT INTO tenancy.memberships(school_id,user_id,role,status)
			VALUES ($1,$2,'teacher','active')`, schoolA, userID)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO tenancy.membership_role_assignments(id,school_id,user_id,role_id)
			SELECT gen_random_uuid(),$1,$2,id FROM authz.school_roles WHERE school_id=$1 AND role_key='teacher'`, schoolA, userID)
		must(t, err)

		challenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		if _, _, _, err := authService.VerifyPassword(ctx, challenge, "incorrect password", "bad-password"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("incorrect password error = %v, want invalid credentials", err)
		}
		challengeHash, err := identity.TokenHash(challenge)
		must(t, err)
		var failedAttempts int
		must(t, admin.QueryRow(ctx, `SELECT failed_attempts FROM identity.login_challenges WHERE token_hash=$1`, challengeHash).Scan(&failedAttempts))
		if failedAttempts != 1 {
			t.Fatalf("persisted password failures = %d, want 1", failedAttempts)
		}
		pendingToken, mfaRequired, enrollmentRequired, err := authService.VerifyPassword(ctx, challenge, password, "first-factor-password")
		must(t, err)
		if pendingToken != "" || !mfaRequired || !enrollmentRequired {
			t.Fatal("MFA-required login did not return a restricted enrollment challenge")
		}
		secret, _, err := authService.BeginRequiredMFAEnrollment(ctx, challenge)
		must(t, err)
		now := time.Now()
		if remaining := 30 - now.Unix()%30; remaining <= 5 {
			time.Sleep(time.Duration(remaining+1) * time.Second)
		}
		now = time.Now()
		enrollmentCodeAt := time.Unix((now.Unix()/30-1)*30, 0)
		code, err := totp.GenerateCodeCustom(secret, enrollmentCodeAt, totp.ValidateOpts{
			Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA256,
		})
		must(t, err)
		if _, err := authService.CompleteRequiredMFAEnrollment(ctx, challenge, "invalid", "invalid-first-mfa"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("invalid first-factor confirmation error = %v, want invalid credentials", err)
		}
		challengeHash, err = identity.TokenHash(challenge)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT failed_attempts FROM identity.login_challenges WHERE token_hash=$1`, challengeHash).Scan(&failedAttempts))
		if failedAttempts != 2 {
			t.Fatalf("persisted first-factor failures = %d, want 2", failedAttempts)
		}
		var enrollmentSecrets, sessionCount int
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.totp_secrets WHERE user_id=$1`, userID).Scan(&enrollmentSecrets))
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.sessions WHERE user_id=$1`, userID).Scan(&sessionCount))
		if enrollmentSecrets != 0 || sessionCount != 0 {
			t.Fatalf("failed first-factor confirmation left secrets=%d sessions=%d", enrollmentSecrets, sessionCount)
		}
		sessionToken, err := authService.CompleteRequiredMFAEnrollment(ctx, challenge, code, "confirm-first-mfa")
		must(t, err)
		if replayToken, err := authService.CompleteRequiredMFAEnrollment(ctx, challenge, code, "replay-first-mfa"); !errors.Is(err, identity.ErrInvalidCredentials) || replayToken != "" {
			t.Fatalf("first-factor challenge replay token=%q error=%v, want invalid credentials and no token", replayToken, err)
		}
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.sessions WHERE user_id=$1`, userID).Scan(&sessionCount))
		if sessionCount != 1 {
			t.Fatalf("first-factor session count after replay = %d, want 1", sessionCount)
		}
		me, err := authService.Me(ctx, sessionToken)
		must(t, err)
		if me.ID != userID {
			t.Fatalf("first-MFA session principal = %s, want %s", me.ID, userID)
		}

		mfaChallenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		pendingToken, required, enrollmentRequired, err := authService.VerifyPassword(ctx, mfaChallenge, password, "mfa-password")
		must(t, err)
		if pendingToken != "" || !required || enrollmentRequired {
			t.Fatal("MFA login issued a session before TOTP verification")
		}
		if _, err := authService.Me(ctx, pendingToken); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("empty pending-MFA session error = %v, want unauthenticated", err)
		}
		if _, err := authService.VerifyTOTP(ctx, mfaChallenge, "invalid", "bad-totp"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("invalid TOTP error = %v, want invalid credentials", err)
		}
		mfaHash, err := identity.TokenHash(mfaChallenge)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT failed_attempts FROM identity.login_challenges WHERE token_hash=$1`, mfaHash).Scan(&failedAttempts))
		if failedAttempts != 1 {
			t.Fatalf("persisted TOTP failures = %d, want 1", failedAttempts)
		}
		code, err = totp.GenerateCodeCustom(secret, time.Now(), totp.ValidateOpts{
			Period: 30, Skew: 1, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA256,
		})
		must(t, err)
		mfaSession, err := authService.VerifyTOTP(ctx, mfaChallenge, code, "valid-totp")
		must(t, err)
		mfaMe, err := authService.Me(ctx, mfaSession)
		must(t, err)
		if mfaMe.ID != userID {
			t.Fatalf("MFA session principal = %s, want %s", mfaMe.ID, userID)
		}
		mfaSessionHash, err := identity.TokenHash(mfaSession)
		must(t, err)
		var passwordAuthenticatedAt time.Time
		var mfaAuthenticatedAt *time.Time
		must(t, admin.QueryRow(ctx, `SELECT password_authenticated_at,mfa_authenticated_at
			FROM identity.sessions WHERE token_hash=$1`, mfaSessionHash).
			Scan(&passwordAuthenticatedAt, &mfaAuthenticatedAt))
		if passwordAuthenticatedAt.IsZero() || mfaAuthenticatedAt == nil {
			t.Fatal("MFA session did not persist password and MFA authentication times")
		}
		replayChallenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		if _, required, enrollmentRequired, err := authService.VerifyPassword(ctx, replayChallenge, password, "replay-totp-password"); err != nil || !required || enrollmentRequired {
			t.Fatalf("replay TOTP password step required=%v enrollment=%v error=%v", required, enrollmentRequired, err)
		}
		if replayToken, err := authService.VerifyTOTP(ctx, replayChallenge, code, "replay-totp"); !errors.Is(err, identity.ErrInvalidCredentials) || replayToken != "" {
			t.Fatalf("TOTP replay token=%q error=%v, want invalid credentials and no token", replayToken, err)
		}
		replayHash, err := identity.TokenHash(replayChallenge)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT failed_attempts FROM identity.login_challenges WHERE token_hash=$1`, replayHash).Scan(&failedAttempts))
		if failedAttempts != 1 {
			t.Fatalf("persisted TOTP replay failures = %d, want 1", failedAttempts)
		}
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.sessions WHERE user_id=$1`, userID).Scan(&sessionCount))
		if sessionCount != 2 {
			t.Fatalf("session count after TOTP replay = %d, want 2", sessionCount)
		}
		_, err = admin.Exec(ctx, `WITH old_auth AS (
			SELECT clock_timestamp()-interval '6 minutes' AS authenticated_at
		)
		UPDATE identity.sessions
		SET password_authenticated_at=old_auth.authenticated_at,
		    mfa_authenticated_at=old_auth.authenticated_at
		FROM old_auth WHERE token_hash=$1`, mfaSessionHash)
		must(t, err)
		if _, err := authService.GenerateRecoveryCodes(ctx, mfaSession, "stale-step-up"); !errors.Is(err, identity.ErrRecentAuthenticationRequired) {
			t.Fatalf("stale MFA session error = %v, want recent authentication required", err)
		}
		_, err = admin.Exec(ctx, `UPDATE identity.sessions SET mfa_authenticated_at=NULL WHERE token_hash=$1`, mfaSessionHash)
		must(t, err)
		if _, err := authService.GenerateRecoveryCodes(ctx, mfaSession, "missing-step-up-factor"); !errors.Is(err, identity.ErrRecentAuthenticationRequired) {
			t.Fatalf("session without recent MFA error = %v, want recent authentication required", err)
		}
		_, err = admin.Exec(ctx, `WITH recent_auth AS (
			SELECT clock_timestamp() AS authenticated_at
		)
		UPDATE identity.sessions
		SET password_authenticated_at=recent_auth.authenticated_at,
		    mfa_authenticated_at=recent_auth.authenticated_at
		FROM recent_auth WHERE token_hash=$1`, mfaSessionHash)
		must(t, err)
		if err := authService.DisableMFA(ctx, mfaSession, "disable-required-mfa"); !errors.Is(err, authorization.ErrForbidden) {
			t.Fatalf("disabling role-required MFA error = %v, want forbidden", err)
		}
		_, err = admin.Exec(ctx, `DELETE FROM identity.auth_rate_limits WHERE action='totp'`)
		must(t, err)
		for attempt := 0; attempt < 5; attempt++ {
			if _, _, err := authService.EnrollMFA(ctx, mfaSession); !errors.Is(err, identity.ErrMFAAlreadyEnabled) {
				t.Fatalf("repeat MFA enrollment attempt %d error = %v, want already enabled", attempt+1, err)
			}
		}
		if _, _, err := authService.EnrollMFA(ctx, mfaSession); !errors.Is(err, identity.ErrRateLimited) {
			t.Fatalf("MFA settings lockout error = %v, want rate limited", err)
		}
		_, err = admin.Exec(ctx, `DELETE FROM identity.auth_rate_limits WHERE action='totp'`)
		must(t, err)
		codes, err := authService.GenerateRecoveryCodes(ctx, mfaSession, "generate-recovery-codes")
		must(t, err)
		if len(codes) != 10 {
			t.Fatalf("generated recovery-code count = %d, want 10", len(codes))
		}
		replacementPassword := "replacement password long enough"
		if err := authService.RecoverAccount(ctx, email, "invalid", replacementPassword, "invalid-recovery-code"); !errors.Is(err, identity.ErrInvalidRecoveryCode) {
			t.Fatalf("invalid recovery code error = %v, want invalid recovery code", err)
		}
		if _, err := authService.Me(ctx, mfaSession); err != nil {
			t.Fatalf("invalid recovery code revoked the existing session: %v", err)
		}
		must(t, authService.RecoverAccount(ctx, email, codes[0], replacementPassword, "valid-recovery-code"))
		if err := authService.RecoverAccount(ctx, email, codes[0], password, "replayed-recovery-code"); !errors.Is(err, identity.ErrInvalidRecoveryCode) {
			t.Fatalf("replayed recovery code error = %v, want invalid recovery code", err)
		}
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.recovery_codes WHERE user_id=$1`, userID).Scan(&sessionCount))
		if sessionCount != 0 {
			t.Fatalf("recovery codes after successful recovery = %d, want 0", sessionCount)
		}
		if _, err := authService.Me(ctx, mfaSession); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("session after recovery error = %v, want unauthenticated", err)
		}
		oldPasswordChallenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		if _, _, _, err := authService.VerifyPassword(ctx, oldPasswordChallenge, password, "old-password-after-recovery"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("old password after recovery error = %v, want invalid credentials", err)
		}
		pendingToken, required, enrollmentRequired, err = authService.VerifyPassword(ctx, oldPasswordChallenge, replacementPassword, "new-password-after-recovery")
		must(t, err)
		if pendingToken != "" || !required || enrollmentRequired {
			t.Fatal("recovered account did not require its enrolled MFA factor")
		}
		if _, err := admin.Exec(ctx, `DELETE FROM identity.auth_rate_limits WHERE action='login'`); err != nil {
			t.Fatal(err)
		}
		lockoutChallenge, err := authService.LoginChallenge(ctx, email)
		must(t, err)
		for attempt := 0; attempt < 5; attempt++ {
			if _, _, _, err := authService.VerifyPassword(ctx, lockoutChallenge, "wrong password", "lockout-attempt"); !errors.Is(err, identity.ErrInvalidCredentials) {
				t.Fatalf("failed password attempt %d error = %v, want invalid credentials", attempt+1, err)
			}
		}
		if _, _, _, err := authService.VerifyPassword(ctx, lockoutChallenge, "wrong password", "lockout-blocked"); !errors.Is(err, identity.ErrRateLimited) {
			t.Fatalf("locked challenge error = %v, want rate limited", err)
		}
		lockoutHash, err := identity.TokenHash(lockoutChallenge)
		must(t, err)
		must(t, admin.QueryRow(ctx, `SELECT failed_attempts FROM identity.login_challenges WHERE token_hash=$1`, lockoutHash).Scan(&failedAttempts))
		if failedAttempts != 5 {
			t.Fatalf("failed password attempts before lockout = %d, want 5", failedAttempts)
		}
		if _, _, err := authService.EnrollMFA(ctx, mfaSession); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("revoked-session MFA enrollment error = %v, want unauthenticated", err)
		}
		if err := authService.ConfirmMFA(ctx, mfaSession, code, "revoked-confirm-mfa"); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("revoked-session MFA confirmation error = %v, want unauthenticated", err)
		}
		if err := authService.DisableMFA(ctx, mfaSession, "revoked-disable-mfa"); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("revoked-session MFA disable error = %v, want unauthenticated", err)
		}
		if _, err := authService.GenerateRecoveryCodes(ctx, mfaSession, "revoked-recovery-codes"); !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatalf("revoked-session recovery-code error = %v, want unauthenticated", err)
		}
	})
	t.Run("invitation acceptance provisions exact membership atomically", func(t *testing.T) {
		reset(t)
		_, err := admin.Exec(ctx, `UPDATE tenancy.memberships SET role='school_admin' WHERE school_id=$1 AND user_id=$2`, schoolA, userA)
		must(t, err)
		_, err = admin.Exec(ctx, `UPDATE tenancy.membership_role_assignments SET revoked_at=clock_timestamp()
			WHERE school_id=$1 AND user_id=$2 AND revoked_at IS NULL`, schoolA, userA)
		must(t, err)
		_, err = admin.Exec(ctx, `INSERT INTO tenancy.membership_role_assignments(id,school_id,user_id,role_id,assigned_by)
			SELECT gen_random_uuid(),$1,$2,id,$2 FROM authz.school_roles WHERE school_id=$1 AND role_key='school_admin'`, schoolA, userA)
		must(t, err)

		key := bytes.Repeat([]byte{0x4a}, 32)
		flow := app.NewServiceWithIdentityEncryptionKey(pool, key)
		var teacherRoleID, gateRoleID string
		must(t, admin.QueryRow(ctx, `SELECT id::text FROM authz.school_roles WHERE school_id=$1 AND role_key='teacher'`, schoolA).Scan(&teacherRoleID))
		must(t, admin.QueryRow(ctx, `SELECT id::text FROM authz.school_roles WHERE school_id=$1 AND role_key='gate_officer'`, schoolA).Scan(&gateRoleID))

		invitationToken := func(t *testing.T, invitation identity.Invitation) string {
			t.Helper()
			var recipient, keyName string
			var ciphertext []byte
			must(t, admin.QueryRow(ctx, `SELECT recipient,idempotency_key,payload_ciphertext FROM identity.email_outbox WHERE idempotency_key=$1`,
				"invitation:"+invitation.ID).Scan(&recipient, &keyName, &ciphertext))
			message, err := identity.BuildInvitationEmail(key, ciphertext, keyName, recipient, "http://127.0.0.1:4173")
			must(t, err)
			for _, line := range strings.Split(string(message), "\r\n") {
				if !strings.Contains(line, "/accept-invitation#") {
					continue
				}
				link, err := url.Parse(strings.TrimSpace(line))
				must(t, err)
				values, err := url.ParseQuery(link.Fragment)
				must(t, err)
				return values.Get("token")
			}
			t.Fatal("invitation email did not contain a fragment token")
			return ""
		}

		newEmail, newPassword := "new.teacher@example.test", "new user's safe password"
		newInvite, err := flow.CreateSchoolInvitation(ctx, tokenA, schoolA, identity.InvitationInput{Email: newEmail, RoleID: teacherRoleID}, "invite-new-account")
		must(t, err)
		newToken := invitationToken(t, newInvite)
		must(t, flow.AcceptInvitation(ctx, newToken, newPassword, "accept-new-account"))
		var newUserID, status, legacyRole, assignedRole string
		var verifiedAt *time.Time
		must(t, admin.QueryRow(ctx, `SELECT id::text,status,email_verified_at FROM identity.users WHERE email=$1`, newEmail).
			Scan(&newUserID, &status, &verifiedAt))
		must(t, admin.QueryRow(ctx, `SELECT m.role,r.role_key FROM tenancy.memberships m
			JOIN tenancy.membership_role_assignments a ON a.school_id=m.school_id AND a.user_id=m.user_id AND a.revoked_at IS NULL
			JOIN authz.school_roles r ON r.school_id=a.school_id AND r.id=a.role_id
			WHERE m.school_id=$1 AND m.user_id=$2`, schoolA, newUserID).Scan(&legacyRole, &assignedRole))
		if status != "active" || verifiedAt == nil || legacyRole != "teacher" || assignedRole != "teacher" {
			t.Fatalf("new invitee account/membership = %s, %v, %s, %s", status, verifiedAt, legacyRole, assignedRole)
		}
		var acceptedBy string
		must(t, admin.QueryRow(ctx, `SELECT accepted_by_user_id::text FROM identity.invitations WHERE id=$1`, newInvite.ID).Scan(&acceptedBy))
		if acceptedBy != newUserID {
			t.Fatalf("invitation accepted_by = %s, want %s", acceptedBy, newUserID)
		}
		challenge, err := flow.LoginChallenge(ctx, newEmail)
		must(t, err)
		_, mfaRequired, enrollmentRequired, err := flow.VerifyPassword(ctx, challenge, newPassword, "invitee-first-login")
		must(t, err)
		if !mfaRequired || !enrollmentRequired {
			t.Fatal("teacher invitation did not require first-factor MFA")
		}
		if err := flow.AcceptInvitation(ctx, newToken, newPassword, "replay-new-invitation"); !errors.Is(err, identity.ErrInvitationNotFound) {
			t.Fatalf("invitation replay error = %v, want not found", err)
		}
		revokedEmail := "revoked.invitee@example.test"
		revokedInvite, err := flow.CreateSchoolInvitation(ctx, tokenA, schoolA, identity.InvitationInput{Email: revokedEmail, RoleID: teacherRoleID}, "invite-revoked-account")
		must(t, err)
		revokedToken := invitationToken(t, revokedInvite)
		must(t, flow.RevokeSchoolInvitation(ctx, tokenA, schoolA, revokedInvite.ID, "revoke-invitation"))
		if err := flow.AcceptInvitation(ctx, revokedToken, newPassword, "accept-revoked-invitation"); !errors.Is(err, identity.ErrInvitationNotFound) {
			t.Fatalf("revoked invitation error = %v, want not found", err)
		}

		expiredEmail := "expired.invitee@example.test"
		expiredInvite, err := flow.CreateSchoolInvitation(ctx, tokenA, schoolA, identity.InvitationInput{Email: expiredEmail, RoleID: teacherRoleID}, "invite-expired-account")
		must(t, err)
		expiredToken := invitationToken(t, expiredInvite)
		_, err = admin.Exec(ctx, `UPDATE identity.invitations
			SET created_at=clock_timestamp()-interval '72 hours',
			    expires_at=clock_timestamp()-interval '1 hour'
			WHERE id=$1`, expiredInvite.ID)
		must(t, err)
		if err := flow.AcceptInvitation(ctx, expiredToken, newPassword, "accept-expired-invitation"); !errors.Is(err, identity.ErrInvitationNotFound) {
			t.Fatalf("expired invitation error = %v, want not found", err)
		}
		var rejectedInviteUsers int
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM identity.users WHERE email IN ($1,$2)`, revokedEmail, expiredEmail).Scan(&rejectedInviteUsers))
		if rejectedInviteUsers != 0 {
			t.Fatalf("revoked/expired invitations created %d user accounts, want 0", rejectedInviteUsers)
		}

		existingEmail, existingPassword := "existing.staff@example.test", "existing staff current pass"
		existingUserID, err := flow.Signup(ctx, existingEmail, existingPassword, "create-existing-account")
		must(t, err)
		var recipient, emailKey string
		var emailCiphertext []byte
		must(t, admin.QueryRow(ctx, `SELECT recipient,idempotency_key,payload_ciphertext FROM identity.email_outbox WHERE user_id=$1`, existingUserID).
			Scan(&recipient, &emailKey, &emailCiphertext))
		verificationMessage, err := identity.BuildVerificationEmail(key, emailCiphertext, emailKey, recipient, "http://127.0.0.1:4173")
		must(t, err)
		var verificationToken string
		for _, line := range strings.Split(string(verificationMessage), "\r\n") {
			if strings.Contains(line, "/verify-email?token=") {
				link, parseErr := url.Parse(strings.TrimSpace(line))
				must(t, parseErr)
				verificationToken = link.Query().Get("token")
				break
			}
		}
		if verificationToken == "" {
			t.Fatal("existing account verification email did not contain a token")
		}
		must(t, flow.VerifyEmail(ctx, verificationToken, "verify-existing-account"))
		var originalPasswordHash string
		must(t, admin.QueryRow(ctx, `SELECT password_hash FROM identity.password_credentials WHERE user_id=$1`, existingUserID).Scan(&originalPasswordHash))
		existingInvite, err := flow.CreateSchoolInvitation(ctx, tokenA, schoolA, identity.InvitationInput{Email: existingEmail, RoleID: gateRoleID}, "invite-existing-account")
		must(t, err)
		existingToken := invitationToken(t, existingInvite)
		if err := flow.AcceptInvitation(ctx, existingToken, "not the current password", "bad-existing-password"); !errors.Is(err, identity.ErrInvalidCredentials) {
			t.Fatalf("existing account wrong password error = %v, want invalid credentials", err)
		}
		var acceptedAt *time.Time
		must(t, admin.QueryRow(ctx, `SELECT accepted_at FROM identity.invitations WHERE id=$1`, existingInvite.ID).Scan(&acceptedAt))
		if acceptedAt != nil {
			t.Fatal("wrong existing-account password consumed the invitation")
		}
		must(t, flow.AcceptInvitation(ctx, existingToken, existingPassword, "accept-existing-account"))
		var unchangedPasswordHash string
		must(t, admin.QueryRow(ctx, `SELECT password_hash FROM identity.password_credentials WHERE user_id=$1`, existingUserID).Scan(&unchangedPasswordHash))
		if unchangedPasswordHash != originalPasswordHash {
			t.Fatal("invitation acceptance replaced the existing password")
		}
		gateChallenge, err := flow.LoginChallenge(ctx, existingEmail)
		must(t, err)
		gateSession, mfaRequired, enrollmentRequired, err := flow.VerifyPassword(ctx, gateChallenge, existingPassword, "gate-officer-login")
		must(t, err)
		if gateSession == "" || mfaRequired || enrollmentRequired {
			t.Fatal("non-MFA role login did not issue a password-authenticated session")
		}
		gateSessionHash, err := identity.TokenHash(gateSession)
		must(t, err)
		var passwordAuthenticatedAt time.Time
		var mfaAuthenticatedAt *time.Time
		must(t, admin.QueryRow(ctx, `SELECT password_authenticated_at,mfa_authenticated_at
			FROM identity.sessions WHERE token_hash=$1`, gateSessionHash).
			Scan(&passwordAuthenticatedAt, &mfaAuthenticatedAt))
		if passwordAuthenticatedAt.IsZero() || mfaAuthenticatedAt != nil {
			t.Fatal("non-MFA session assurance fields were incorrect")
		}
	})
	t.Run("tenant isolation and pagination", func(t *testing.T) {
		reset(t)
		me, err := service.Me(ctx, tokenA)
		must(t, err)
		if me.ID != userA || me.CSRFToken != identity.CSRFToken(tokenA) {
			t.Fatal(me)
		}
		school, err := service.School(ctx, tokenA, schoolA)
		must(t, err)
		if school.ID != schoolA {
			t.Fatal(school)
		}
		_, err = service.School(ctx, tokenA, schoolB)
		if !errors.Is(err, tenancy.ErrNotFound) {
			t.Fatal("cross-school read", err)
		}
		_, err = service.School(ctx, tokenB, schoolA)
		if !errors.Is(err, tenancy.ErrNotFound) {
			t.Fatal("reverse cross-school read", err)
		}
		page, err := service.Schools(ctx, tokenA, "1", "")
		must(t, err)
		if len(page.Items) != 1 || page.Items[0].ID != schoolA || page.NextCursor == nil {
			t.Fatal(page)
		}
		page, err = service.Schools(ctx, tokenA, "1", *page.NextCursor)
		must(t, err)
		if len(page.Items) != 1 || page.Items[0].ID != schoolC || page.NextCursor != nil {
			t.Fatal(page)
		}
		_, err = service.School(ctx, "bad", "not-uuid")
		if !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal("validation before auth")
		}
	})
	t.Run("revoked and expired credentials", func(t *testing.T) {
		for _, tc := range []struct {
			name, query string
			auth        bool
		}{
			{"disabled user", `UPDATE identity.users SET status='disabled' WHERE id='` + userA + `'`, true},
			{"revoked session", `UPDATE identity.sessions SET revoked_at=clock_timestamp() WHERE id='` + sessionA + `'`, true},
			{"revoked membership", `UPDATE tenancy.memberships SET status='revoked',revoked_at=clock_timestamp() WHERE school_id='` + schoolA + `'`, false},
			{"suspended school", `UPDATE tenancy.schools SET status='suspended' WHERE id='` + schoolA + `'`, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				reset(t)
				_, err := admin.Exec(ctx, tc.query)
				must(t, err)
				_, err = service.School(ctx, tokenA, schoolA)
				want := tenancy.ErrNotFound
				if tc.auth {
					want = identity.ErrUnauthenticated
				}
				if !errors.Is(err, want) {
					t.Fatal(err)
				}
			})
		}
		reset(t)
		_, err := admin.Exec(ctx, `UPDATE identity.sessions SET expires_at=clock_timestamp()-interval '1 microsecond' WHERE id=$1`, sessionA)
		must(t, err)
		_, err = service.Me(ctx, tokenA)
		if !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal("expired session accepted", err)
		}
	})
	t.Run("session expiry after lock wait", func(t *testing.T) {
		reset(t)
		tx, err := admin.Begin(ctx)
		must(t, err)
		defer db.Rollback(tx)
		_, err = tx.Exec(ctx, `UPDATE identity.sessions SET expires_at=clock_timestamp()+interval '200 milliseconds' WHERE id=$1`, sessionA)
		must(t, err)

		type authResult struct{ err error }
		result := make(chan authResult, 1)
		go func() { _, err := service.Me(ctx, tokenA); result <- authResult{err: err} }()

		deadline := time.Now().Add(5 * time.Second)
		waiting := false
		for time.Now().Before(deadline) {
			var n int
			err = admin.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
                WHERE usename=$1 AND wait_event_type='Lock'
                  AND position('identity.sessions' in query)>0`, runtimeCfg.User).Scan(&n)
			must(t, err)
			if n > 0 {
				waiting = true
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !waiting {
			t.Fatal("authentication did not wait for the session lock")
		}

		for {
			var expired bool
			must(t, tx.QueryRow(ctx, `SELECT expires_at<=clock_timestamp() FROM identity.sessions WHERE id=$1`, sessionA).Scan(&expired))
			if expired {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("session did not expire while authentication waited")
			}
			time.Sleep(10 * time.Millisecond)
		}
		must(t, tx.Commit(ctx))
		select {
		case got := <-result:
			if !errors.Is(got.err, identity.ErrUnauthenticated) {
				t.Fatalf("expired session accepted after lock wait: %v", got.err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("authentication remained blocked after releasing the session lock")
		}
	})
	t.Run("RLS default deny and runtime grants", func(t *testing.T) {
		reset(t)
		for _, table := range []string{"identity.users", "identity.sessions", "tenancy.schools", "tenancy.memberships"} {
			var n int
			must(t, pool.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&n))
			if n != 0 {
				t.Fatal("unscoped visibility", table, n)
			}
		}
		tx, err := pool.Begin(ctx)
		must(t, err)
		defer db.Rollback(tx)
		_, err = service.Identity.Authenticate(ctx, tx, tokenA, false)
		must(t, err)
		var n int
		must(t, tx.QueryRow(ctx, `SELECT count(*) FROM tenancy.memberships WHERE user_id=$1`, userB).Scan(&n))
		if n != 0 {
			t.Fatal("membership directory leaked")
		}
		_, err = tx.Exec(ctx, `UPDATE tenancy.memberships SET status='revoked' WHERE school_id=$1`, schoolA)
		if err == nil {
			t.Fatal("runtime may mutate membership status")
		}
		db.Rollback(tx)
		_, err = pool.Exec(ctx, `SELECT * FROM audit.events`)
		if err == nil {
			t.Fatal("runtime can read audit")
		}
		unsafe, err := db.Open(ctx, adminURL)
		if unsafe != nil {
			unsafe.Close()
		}
		if err == nil {
			t.Fatal("superuser accepted")
		}
	})
	t.Run("pool context reset commit rollback cancellation", func(t *testing.T) {
		reset(t)
		cfg, err := pgxpool.ParseConfig(runtimeURL)
		must(t, err)
		cfg.MaxConns = 1
		single, err := pgxpool.NewWithConfig(ctx, cfg)
		must(t, err)
		defer single.Close()
		for _, mode := range []string{"commit", "rollback", "cancel"} {
			tx, err := single.Begin(ctx)
			must(t, err)
			_, err = service.Identity.Authenticate(ctx, tx, tokenA, false)
			must(t, err)
			_, err = service.Tenancy.Get(ctx, tx, userA, schoolA)
			must(t, err)
			if mode == "commit" {
				must(t, tx.Commit(ctx))
			} else if mode == "rollback" {
				db.Rollback(tx)
			} else {
				c, cancel := context.WithTimeout(ctx, 20*time.Millisecond)
				_, err = tx.Exec(c, `SELECT pg_sleep(5)`)
				cancel()
				if err == nil {
					t.Fatal("canceled query succeeded")
				}
				db.Rollback(tx)
			}
			var n int
			must(t, single.QueryRow(ctx, `SELECT count(*) FROM tenancy.schools`).Scan(&n))
			if n != 0 {
				t.Fatal("school context leaked", mode)
			}
			must(t, single.QueryRow(ctx, `SELECT count(*) FROM identity.sessions`).Scan(&n))
			if n != 0 {
				t.Fatal("session context leaked", mode)
			}
		}
	})
	t.Run("logout audit atomicity and concurrent idempotency", func(t *testing.T) {
		reset(t)
		err := service.Logout(ctx, tokenA, strings.Repeat("x", 65))
		if err == nil {
			t.Fatal("invalid audit accepted")
		}
		_, err = service.Me(ctx, tokenA)
		must(t, err)
		var wg sync.WaitGroup
		errs := make(chan error, 2)
		for range 2 {
			wg.Add(1)
			go func() { defer wg.Done(); errs <- service.Logout(ctx, tokenA, "test-request") }()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			must(t, err)
		}
		var n int
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM audit.events WHERE subject_id=$1`, sessionA).Scan(&n))
		if n != 1 {
			t.Fatal("duplicate or missing audit", n)
		}
		_, err = service.Me(ctx, tokenA)
		if !errors.Is(err, identity.ErrUnauthenticated) {
			t.Fatal("revoked session accepted", err)
		}
	})
	t.Run("membership revocation waits for authorized read", func(t *testing.T) {
		reset(t)
		tx, err := pool.Begin(ctx)
		must(t, err)
		defer db.Rollback(tx)
		_, err = service.Identity.Authenticate(ctx, tx, tokenA, false)
		must(t, err)
		_, err = service.Tenancy.Get(ctx, tx, userA, schoolA)
		must(t, err)
		writer, err := admin.Acquire(ctx)
		must(t, err)
		defer writer.Release()
		pid := writer.Conn().PgConn().PID()
		done := make(chan error, 1)
		c, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		go func() {
			_, err := writer.Exec(c, `UPDATE tenancy.memberships SET status='revoked',revoked_at=clock_timestamp() WHERE school_id=$1 AND user_id=$2`, schoolA, userA)
			done <- err
		}()
		deadline := time.Now().Add(2 * time.Second)
		blocked := false
		for time.Now().Before(deadline) {
			must(t, admin.QueryRow(ctx, `SELECT cardinality(pg_blocking_pids($1))>0`, pid).Scan(&blocked))
			if blocked {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if !blocked {
			db.Rollback(tx)
			<-done
			t.Fatal("revocation did not wait for authorization lock")
		}
		must(t, tx.Commit(ctx))
		must(t, <-done)
		_, err = service.School(ctx, tokenA, schoolA)
		if !errors.Is(err, tenancy.ErrNotFound) {
			t.Fatal("access after revocation commit", err)
		}
	})
	t.Run("database constraints", func(t *testing.T) {
		reset(t)
		for _, query := range []string{
			`UPDATE identity.sessions SET token_hash='short'::bytea WHERE id='` + sessionA + `'`,
			`UPDATE identity.sessions SET expires_at=created_at+interval '9 hours' WHERE id='` + sessionA + `'`,
			`UPDATE tenancy.memberships SET status='revoked' WHERE school_id='` + schoolA + `'`,
			`UPDATE tenancy.memberships SET role='superuser' WHERE school_id='` + schoolA + `'`,
			`UPDATE tenancy.schools SET display_name=' ' WHERE id='` + schoolA + `'`,
			`INSERT INTO tenancy.memberships SELECT * FROM tenancy.memberships LIMIT 1`,
			`DELETE FROM identity.users WHERE id='` + userA + `'`,
		} {
			if _, err := admin.Exec(ctx, query); err == nil {
				t.Fatal("constraint not enforced", query)
			}
		}
	})
	t.Run("HTTP with real PostgreSQL", func(t *testing.T) {
		reset(t)
		h, err := app.NewHandler(service, "https://school.example", slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
		must(t, err)
		for _, tc := range []struct {
			path, token string
			status      int
		}{{"/api/v1/me", tokenA, 200}, {"/api/v1/me", "", 401}, {"/api/v1/me/schools", tokenA, 200}, {"/api/v1/me/schools?limit=101", tokenA, 422}, {"/api/v1/schools/" + schoolB, tokenA, 404}, {"/api/v1/schools/invalid", tokenA, 422}, {"/health/ready", "", 200}, {"/health/live", "", 200}, {"/missing", "", 404}} {
			r := httptest.NewRequest("GET", tc.path, nil)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: app.CookieName, Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("%s: %d %s", tc.path, w.Code, w.Body.String())
			}
			var payload map[string]any
			must(t, json.Unmarshal(w.Body.Bytes(), &payload))
			if tc.status >= 400 && payload["status"] != float64(tc.status) {
				t.Fatal("problem status mismatch")
			}
		}
	})
	t.Run("custom school role API enforces delegable permissions and audit", func(t *testing.T) {
		reset(t)
		_, err := admin.Exec(ctx, `UPDATE tenancy.membership_role_assignments a
			SET role_id=r.id
			FROM authz.school_roles r
			WHERE a.school_id=r.school_id AND r.role_key='school_admin'
			  AND a.user_id=$1 AND a.school_id=$2`, userA, schoolA)
		must(t, err)
		h, err := app.NewHandler(service, "https://school.example", slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
		must(t, err)
		call := func(method, path, body, token string) *httptest.ResponseRecorder {
			t.Helper()
			req := httptest.NewRequest(method, path, strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			if token != "" {
				req.AddCookie(&http.Cookie{Name: app.CookieName, Value: token})
				if method != http.MethodGet {
					req.Header.Set("Origin", "https://school.example")
					req.Header.Set("X-CSRF-Token", identity.CSRFToken(token))
				}
			}
			recorder := httptest.NewRecorder()
			h.ServeHTTP(recorder, req)
			return recorder
		}

		catalog := call(http.MethodGet, "/api/v1/schools/"+schoolA+"/role-permissions", "", tokenA)
		if catalog.Code != http.StatusOK {
			t.Fatalf("delegable permission catalog: %d %s", catalog.Code, catalog.Body.String())
		}
		var permissions []map[string]any
		must(t, json.Unmarshal(catalog.Body.Bytes(), &permissions))
		if len(permissions) != 2 || permissions[0]["key"] != "school.profile.read" || permissions[1]["key"] != "school.roles.read" {
			t.Fatalf("delegable permissions = %#v", permissions)
		}
		noCSRFRequest := httptest.NewRequest(http.MethodPost, "/api/v1/schools/"+schoolA+"/roles",
			strings.NewReader(`{"displayName":"CSRF Bypass","permissions":["school.profile.read"]}`))
		noCSRFRequest.AddCookie(&http.Cookie{Name: app.CookieName, Value: tokenA})
		noCSRFResponse := httptest.NewRecorder()
		h.ServeHTTP(noCSRFResponse, noCSRFRequest)
		if noCSRFResponse.Code != http.StatusForbidden {
			t.Fatalf("missing CSRF validation status = %d", noCSRFResponse.Code)
		}

		_, err = admin.Exec(ctx, `UPDATE tenancy.membership_role_assignments a
			SET role_id=r.id
			FROM authz.school_roles r
			WHERE a.school_id=r.school_id AND r.role_key='teacher'
			  AND a.user_id=$1 AND a.school_id=$2`, userA, schoolA)
		must(t, err)
		forbidden := call(http.MethodPost, "/api/v1/schools/"+schoolA+"/roles",
			`{"displayName":"Role Editor","permissions":["school.profile.read"]}`, tokenA)
		if forbidden.Code != http.StatusForbidden {
			t.Fatalf("teacher create status = %d: %s", forbidden.Code, forbidden.Body.String())
		}
		hiddenRoleCatalog := call(http.MethodGet, "/api/v1/schools/"+schoolA+"/roles", "", tokenA)
		if hiddenRoleCatalog.Code != http.StatusForbidden {
			t.Fatalf("teacher role-list status = %d: %s", hiddenRoleCatalog.Code, hiddenRoleCatalog.Body.String())
		}

		_, err = admin.Exec(ctx, `UPDATE tenancy.membership_role_assignments a
			SET role_id=r.id
			FROM authz.school_roles r
			WHERE a.school_id=r.school_id AND r.role_key='school_admin'
			  AND a.user_id=$1 AND a.school_id=$2`, userA, schoolA)
		must(t, err)
		nonDelegable := call(http.MethodPost, "/api/v1/schools/"+schoolA+"/roles",
			`{"displayName":"Overpowered Role","permissions":["school.membership.manage"]}`, tokenA)
		if nonDelegable.Code != http.StatusUnprocessableEntity {
			t.Fatalf("nondelegable permission status = %d: %s", nonDelegable.Code, nonDelegable.Body.String())
		}

		created := call(http.MethodPost, "/api/v1/schools/"+schoolA+"/roles",
			`{"displayName":"Student Support","permissions":["school.profile.read"]}`, tokenA)
		if created.Code != http.StatusCreated {
			t.Fatalf("create role status = %d: %s", created.Code, created.Body.String())
		}
		var role map[string]any
		must(t, json.Unmarshal(created.Body.Bytes(), &role))
		if role["key"] != "student_support" || role["system"] != false || role["mfaRequired"] != false {
			t.Fatalf("created role = %#v", role)
		}
		roleID, ok := role["id"].(string)
		if !ok || !identifier.Valid(roleID) {
			t.Fatalf("invalid role id in response: %#v", role["id"])
		}
		conflict := call(http.MethodPost, "/api/v1/schools/"+schoolA+"/roles",
			`{"displayName":"student support","permissions":["school.profile.read"]}`, tokenA)
		if conflict.Code != http.StatusConflict {
			t.Fatalf("duplicate role status = %d: %s", conflict.Code, conflict.Body.String())
		}

		updated := call(http.MethodPut, "/api/v1/schools/"+schoolA+"/roles/"+roleID,
			`{"displayName":"Student Care","permissions":["school.roles.read"]}`, tokenA)
		if updated.Code != http.StatusOK {
			t.Fatalf("update role status = %d: %s", updated.Code, updated.Body.String())
		}
		must(t, json.Unmarshal(updated.Body.Bytes(), &role))
		if role["key"] != "student_support" || role["displayName"] != "Student Care" {
			t.Fatalf("updated role = %#v", role)
		}

		builtinID := ""
		must(t, admin.QueryRow(ctx, `SELECT id::text FROM authz.school_roles WHERE school_id=$1 AND role_key='teacher'`, schoolA).Scan(&builtinID))
		builtinUpdate := call(http.MethodPut, "/api/v1/schools/"+schoolA+"/roles/"+builtinID,
			`{"displayName":"Teacher Override","permissions":["school.profile.read"]}`, tokenA)
		if builtinUpdate.Code != http.StatusNotFound {
			t.Fatalf("built-in update status = %d", builtinUpdate.Code)
		}
		crossSchool := call(http.MethodGet, "/api/v1/schools/"+schoolA+"/roles", "", tokenB)
		if crossSchool.Code != http.StatusNotFound {
			t.Fatalf("cross-school roles status = %d", crossSchool.Code)
		}

		revoked := call(http.MethodDelete, "/api/v1/schools/"+schoolA+"/roles/"+roleID, "", tokenA)
		if revoked.Code != http.StatusNoContent {
			t.Fatalf("revoke role status = %d: %s", revoked.Code, revoked.Body.String())
		}
		roles := call(http.MethodGet, "/api/v1/schools/"+schoolA+"/roles", "", tokenA)
		if roles.Code != http.StatusOK || strings.Contains(roles.Body.String(), roleID) {
			t.Fatalf("revoked role remained visible: %d %s", roles.Code, roles.Body.String())
		}
		var auditCount int
		must(t, admin.QueryRow(ctx, `SELECT count(*) FROM audit.identity_events
			WHERE actor_user_id=$1 AND event_type IN
			('identity.role_created','identity.role_updated','identity.role_revoked')`, userA).Scan(&auditCount))
		if auditCount != 3 {
			t.Fatalf("role audit events = %d, want 3", auditCount)
		}
		var updateDetails []byte
		must(t, admin.QueryRow(ctx, `SELECT details FROM audit.identity_events
			WHERE actor_user_id=$1 AND subject_id=$2 AND event_type='identity.role_updated'`, userA, roleID).Scan(&updateDetails))
		var change map[string]any
		must(t, json.Unmarshal(updateDetails, &change))
		before := change["before"].(map[string]any)
		after := change["after"].(map[string]any)
		if before["displayName"] != "Student Support" || after["displayName"] != "Student Care" {
			t.Fatalf("role audit transition = %#v", change)
		}
	})
	t.Run("migration rollback reapply", func(t *testing.T) {
		must(t, migrate.Run(ctx, adminURL, "down"))
		must(t, migrate.Run(ctx, adminURL, "down"))
		must(t, migrate.Run(ctx, adminURL, "up"))
		must(t, db.Ready(ctx, pool))
	})
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(fmt.Sprintf("%+v", err))
	}
}
