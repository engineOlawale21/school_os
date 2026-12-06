package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"schoolos.local/backend/internal/modules/audit"
	"schoolos.local/backend/internal/modules/authorization"
	"schoolos.local/backend/internal/modules/identity"
	"schoolos.local/backend/internal/modules/tenancy"
	"schoolos.local/backend/internal/platform/db"
)

type Me struct {
	ID        string `json:"id"`
	CSRFToken string `json:"csrfToken"`
}

type SignupRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type SignupResponse struct {
	Accepted bool `json:"accepted"`
}

type VerifyEmailRequest struct {
	Token string `json:"token"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type LoginChallengeResponse struct {
	ChallengeToken string `json:"challengeToken"`
}
type LoginVerifyRequest struct {
	ChallengeToken string `json:"challengeToken"`
	Password       string `json:"password"`
}
type LoginVerifyResponse struct {
	MFAChallengeToken     string `json:"mfaChallengeToken,omitempty"`
	MFARequired           bool   `json:"mfaRequired"`
	MFAEnrollmentRequired bool   `json:"mfaEnrollmentRequired,omitempty"`
}

type TOTPVerifyRequest struct {
	ChallengeToken string `json:"challengeToken"`
	Code           string `json:"code"`
}

type TOTPConfirmRequest struct {
	Code string `json:"code"`
}

type MFAEnrollmentRequest struct {
	ChallengeToken string `json:"challengeToken"`
}

type MFAEnrollmentConfirmRequest struct {
	ChallengeToken string `json:"challengeToken"`
	Code           string `json:"code"`
}

type EnrollMFAResponse struct {
	Secret   string `json:"secret"`
	SetupURI string `json:"setupUri"`
}

type RecoveryCodesResponse struct {
	Codes []string `json:"codes"`
}
type RecoverRequest struct {
	Email        string `json:"email"`
	RecoveryCode string `json:"recoveryCode"`
	NewPassword  string `json:"newPassword"`
}

type InvitationAcceptanceRequest struct {
	Token    string `json:"token"`
	Password string `json:"password"`
}

type InvitationAcceptanceResponse struct {
	Accepted bool `json:"accepted"`
}

type BootstrapRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type BootstrapResponse struct {
	UserID string `json:"userId"`
}

type SchoolRoleRequest = authorization.Input

type Service struct {
	Pool          *pgxpool.Pool
	Identity      identity.Service
	Tenancy       tenancy.Service
	Authorization authorization.Service
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{
		Pool:          pool,
		Identity:      identity.Service{Audit: audit.Service{}},
		Authorization: authorization.Service{Audit: audit.Service{}},
	}
}

func NewServiceWithIdentityEncryptionKey(pool *pgxpool.Pool, key []byte) *Service {
	service := NewService(pool)
	service.Identity.EncryptionKey = append([]byte(nil), key...)
	return service
}

func (s *Service) withPrincipal(ctx context.Context, token string, exclusive bool, fn func(pgx.Tx, identity.Principal) error) error {
	return s.withPrincipalPersisting(ctx, token, exclusive, nil, fn)
}

func (s *Service) withPrincipalPersisting(ctx context.Context, token string, exclusive bool, commitErrors []error, fn func(pgx.Tx, identity.Principal) error) error {
	if _, err := identity.TokenHash(token); err != nil {
		return err
	}
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin request: %w", err)
	}
	defer db.Rollback(tx)
	p, err := s.Identity.Authenticate(ctx, tx, token, exclusive)
	if err != nil {
		return err
	}
	if err := fn(tx, p); err != nil {
		for _, commitErr := range commitErrors {
			if errors.Is(err, commitErr) {
				if commitError := tx.Commit(ctx); commitError != nil {
					return fmt.Errorf("commit failed authenticated request: %w", commitError)
				}
				return err
			}
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit request: %w", err)
	}
	return nil
}

func (s *Service) withMFASettings(ctx context.Context, token string, requireMFA bool, fn func(pgx.Tx, identity.Principal) error) error {
	return s.withPrincipalPersisting(ctx, token, true, []error{
		identity.ErrRateLimited,
		identity.ErrInvalidCredentials,
		identity.ErrMFAAlreadyEnabled,
		identity.ErrMFANotEnrolled,
		authorization.ErrForbidden,
	}, func(tx pgx.Tx, p identity.Principal) error {
		if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow','totp',true),
			set_config('app.auth_user_id',$1,true)`, p.UserID); err != nil {
			return fmt.Errorf("set MFA settings context: %w", err)
		}
		if err := s.Identity.CheckRateLimit(ctx, tx, "mfa-settings:"+p.UserID, "totp", 5, 15*time.Minute); err != nil {
			return err
		}
		if err := s.Identity.RequireRecentAuthentication(ctx, tx, p, requireMFA); err != nil {
			return err
		}
		return fn(tx, p)
	})
}

func (s *Service) withAuthFlow(ctx context.Context, flow string, fn func(pgx.Tx) error) error {
	return s.withAuthFlowPersisting(ctx, flow, nil, fn)
}

func (s *Service) withAuthFlowPersisting(ctx context.Context, flow string, commitErrors []error, fn func(pgx.Tx) error) error {
	tx, err := s.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin request: %w", err)
	}
	defer db.Rollback(tx)
	if _, err := tx.Exec(ctx, `SELECT set_config('app.auth_flow',$1,true)`, flow); err != nil {
		return fmt.Errorf("set auth flow: %w", err)
	}
	if err := fn(tx); err != nil {
		for _, commitErr := range commitErrors {
			if errors.Is(err, commitErr) {
				if commitError := tx.Commit(ctx); commitError != nil {
					return fmt.Errorf("commit failed authentication attempt: %w", commitError)
				}
				return err
			}
		}
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit request: %w", err)
	}
	return nil
}

func (s *Service) Me(ctx context.Context, token string) (Me, error) {
	var result Me
	err := s.withPrincipal(ctx, token, false, func(_ pgx.Tx, p identity.Principal) error {
		result = Me{ID: p.UserID, CSRFToken: identity.CSRFToken(token)}
		return nil
	})
	return result, err
}

func (s *Service) Schools(ctx context.Context, token, limit, cursor string) (tenancy.Page, error) {
	var result tenancy.Page
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		q, err := tenancy.ParseQuery(limit, cursor)
		if err != nil {
			return err
		}
		result, err = s.Tenancy.List(ctx, tx, p.UserID, q)
		return err
	})
	return result, err
}

func (s *Service) School(ctx context.Context, token, id string) (tenancy.School, error) {
	var result tenancy.School
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Tenancy.Get(ctx, tx, p.UserID, id)
		return err
	})
	return result, err
}

func (s *Service) SchoolRolePermissions(ctx context.Context, token, schoolID string) ([]authorization.Permission, error) {
	var result []authorization.Permission
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Authorization.ListPermissions(ctx, tx, p.UserID, schoolID)
		return err
	})
	return result, err
}

func (s *Service) SchoolRoles(ctx context.Context, token, schoolID string) ([]authorization.Role, error) {
	var result []authorization.Role
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Authorization.ListRoles(ctx, tx, p.UserID, schoolID)
		return err
	})
	return result, err
}

func (s *Service) CreateSchoolRole(ctx context.Context, token, schoolID string, input authorization.Input, requestID string) (authorization.Role, error) {
	var result authorization.Role
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Authorization.CreateRole(ctx, tx, p.UserID, schoolID, input, requestID)
		return err
	})
	return result, err
}

func (s *Service) UpdateSchoolRole(ctx context.Context, token, schoolID, roleID string, input authorization.Input, requestID string) (authorization.Role, error) {
	var result authorization.Role
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Authorization.UpdateRole(ctx, tx, p.UserID, schoolID, roleID, input, requestID)
		return err
	})
	return result, err
}

func (s *Service) RevokeSchoolRole(ctx context.Context, token, schoolID, roleID, requestID string) error {
	return s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		return s.Authorization.RevokeRole(ctx, tx, p.UserID, schoolID, roleID, requestID)
	})
}

func (s *Service) CreateSchoolInvitation(ctx context.Context, token, schoolID string, input identity.InvitationInput, requestID string) (identity.Invitation, error) {
	var result identity.Invitation
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		result, err = s.Identity.CreateInvitation(ctx, tx, p.UserID, schoolID, input, requestID)
		return err
	})
	return result, err
}

func (s *Service) SchoolInvitations(ctx context.Context, token, schoolID, limit, cursor string) (identity.InvitationPage, error) {
	var result identity.InvitationPage
	err := s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		query, err := identity.ParseInvitationQuery(limit, cursor)
		if err != nil {
			return err
		}
		result, err = s.Identity.ListInvitations(ctx, tx, p.UserID, schoolID, query)
		return err
	})
	return result, err
}

func (s *Service) RevokeSchoolInvitation(ctx context.Context, token, schoolID, invitationID, requestID string) error {
	return s.withPrincipal(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		return s.Identity.RevokeInvitation(ctx, tx, p.UserID, schoolID, invitationID, requestID)
	})
}

func (s *Service) AcceptInvitation(ctx context.Context, token, password, requestID string) error {
	return s.withAuthFlowPersisting(ctx, "invitation_acceptance", []error{identity.ErrInvalidCredentials, identity.ErrRateLimited}, func(tx pgx.Tx) error {
		claims, err := s.Identity.AcceptInvitation(ctx, tx, token, password, requestID)
		if err != nil {
			return err
		}
		role, err := s.Authorization.ResolveInvitationRole(ctx, tx, claims.UserID, claims.SchoolID, claims.RoleID)
		if err != nil {
			if errors.Is(err, authorization.ErrNotFound) {
				return identity.ErrInvitationNotFound
			}
			return err
		}
		return s.Tenancy.AcceptInvitation(ctx, tx, claims.UserID, claims.SchoolID, claims.RoleID, role.Key, claims.InviterID)
	})
}

func (s *Service) Logout(ctx context.Context, token, requestID string) error {
	err := s.withPrincipal(ctx, token, true, func(tx pgx.Tx, p identity.Principal) error { return s.Identity.Revoke(ctx, tx, p, requestID) })
	if errors.Is(err, identity.ErrUnauthenticated) {
		return nil
	}
	return err
}

func (s *Service) Signup(ctx context.Context, email, password, requestID string) (string, error) {
	var userID string
	err := s.withAuthFlowPersisting(ctx, "signup", []error{identity.ErrRateLimited}, func(tx pgx.Tx) error {
		var err error
		userID, err = s.Identity.Signup(ctx, tx, email, password, requestID)
		return err
	})
	return userID, err
}

func (s *Service) VerifyEmail(ctx context.Context, token, requestID string) error {
	return s.withAuthFlowPersisting(ctx, "verify_email", []error{identity.ErrRateLimited, identity.ErrVerificationFailed}, func(tx pgx.Tx) error {
		return s.Identity.VerifyEmail(ctx, tx, token, requestID)
	})
}

func (s *Service) LoginChallenge(ctx context.Context, email string) (string, error) {
	var challengeToken string
	err := s.withAuthFlowPersisting(ctx, "login", []error{identity.ErrRateLimited, identity.ErrInvalidCredentials}, func(tx pgx.Tx) error {
		var err error
		challengeToken, err = s.Identity.LoginChallenge(ctx, tx, email)
		return err
	})
	return challengeToken, err
}

func (s *Service) VerifyPassword(ctx context.Context, challengeToken, password, requestID string) (string, bool, bool, error) {
	var sessionToken string
	var mfaRequired bool
	var enrollmentRequired bool
	err := s.withAuthFlowPersisting(ctx, "login", []error{identity.ErrInvalidCredentials, identity.ErrRateLimited}, func(tx pgx.Tx) error {
		var err error
		sessionToken, mfaRequired, enrollmentRequired, err = s.Identity.VerifyPassword(ctx, tx, challengeToken, password, requestID)
		return err
	})
	return sessionToken, mfaRequired, enrollmentRequired, err
}

func (s *Service) VerifyTOTP(ctx context.Context, challengeToken, code, requestID string) (string, error) {
	var sessionToken string
	err := s.withAuthFlowPersisting(ctx, "totp", []error{identity.ErrInvalidCredentials, identity.ErrRateLimited}, func(tx pgx.Tx) error {
		var err error
		sessionToken, err = s.Identity.VerifyTOTP(ctx, tx, challengeToken, code, requestID)
		return err
	})
	return sessionToken, err
}

func (s *Service) BeginRequiredMFAEnrollment(ctx context.Context, challengeToken string) (string, string, error) {
	var secret, qrCode string
	err := s.withAuthFlowPersisting(ctx, "totp", []error{identity.ErrInvalidCredentials, identity.ErrRateLimited}, func(tx pgx.Tx) error {
		var err error
		secret, qrCode, err = s.Identity.BeginRequiredMFAEnrollment(ctx, tx, challengeToken)
		return err
	})
	return secret, qrCode, err
}

func (s *Service) CompleteRequiredMFAEnrollment(ctx context.Context, challengeToken, code, requestID string) (string, error) {
	var sessionToken string
	err := s.withAuthFlowPersisting(ctx, "totp", []error{identity.ErrInvalidCredentials, identity.ErrRateLimited}, func(tx pgx.Tx) error {
		var err error
		sessionToken, err = s.Identity.CompleteRequiredMFAEnrollment(ctx, tx, challengeToken, code, requestID)
		return err
	})
	return sessionToken, err
}

func (s *Service) EnrollMFA(ctx context.Context, token string) (string, string, error) {
	var secret, qrCode string
	err := s.withMFASettings(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		secret, qrCode, err = s.Identity.EnrollMFA(ctx, tx, p.UserID)
		return err
	})
	return secret, qrCode, err
}

func (s *Service) ConfirmMFA(ctx context.Context, token, code, requestID string) error {
	return s.withMFASettings(ctx, token, false, func(tx pgx.Tx, p identity.Principal) error {
		return s.Identity.ConfirmMFA(ctx, tx, p.UserID, code, requestID)
	})
}

func (s *Service) DisableMFA(ctx context.Context, token, requestID string) error {
	return s.withMFASettings(ctx, token, true, func(tx pgx.Tx, p identity.Principal) error {
		required, err := s.Authorization.UserRequiresMFA(ctx, tx, p.UserID)
		if err != nil {
			return err
		}
		if required {
			return authorization.ErrForbidden
		}
		return s.Identity.DisableMFA(ctx, tx, p.UserID, requestID)
	})
}

func (s *Service) GenerateRecoveryCodes(ctx context.Context, token, requestID string) ([]string, error) {
	var codes []string
	err := s.withMFASettings(ctx, token, true, func(tx pgx.Tx, p identity.Principal) error {
		var err error
		codes, err = s.Identity.GenerateRecoveryCodes(ctx, tx, p.UserID, requestID)
		return err
	})
	return codes, err
}

func (s *Service) RecoverAccount(ctx context.Context, email, recoveryCode, newPassword, requestID string) error {
	return s.withAuthFlowPersisting(ctx, "recovery", []error{
		identity.ErrRateLimited, identity.ErrInvalidCredentials, identity.ErrInvalidRecoveryCode,
	}, func(tx pgx.Tx) error {
		return s.Identity.RecoverAccount(ctx, tx, email, recoveryCode, newPassword, requestID)
	})
}

func (s *Service) BootstrapOperator(ctx context.Context, email, password, requestID string) (string, error) {
	var userID string
	err := s.withAuthFlow(ctx, "signup", func(tx pgx.Tx) error {
		var err error
		userID, err = s.Identity.BootstrapOperator(ctx, tx, email, password, requestID)
		return err
	})
	return userID, err
}

func (s *Service) Ready(ctx context.Context) error { return db.Ready(ctx, s.Pool) }
