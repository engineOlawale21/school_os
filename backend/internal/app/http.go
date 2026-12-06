package app

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"schoolos.local/backend/internal/modules/authorization"
	"schoolos.local/backend/internal/modules/identity"
	"schoolos.local/backend/internal/modules/tenancy"
	"schoolos.local/backend/internal/platform/identifier"
)

const CookieName = "__Host-schoolos_session"

type Backend interface {
	Me(context.Context, string) (Me, error)
	Schools(context.Context, string, string, string) (tenancy.Page, error)
	School(context.Context, string, string) (tenancy.School, error)
	SchoolRolePermissions(context.Context, string, string) ([]authorization.Permission, error)
	SchoolRoles(context.Context, string, string) ([]authorization.Role, error)
	CreateSchoolRole(context.Context, string, string, authorization.Input, string) (authorization.Role, error)
	UpdateSchoolRole(context.Context, string, string, string, authorization.Input, string) (authorization.Role, error)
	RevokeSchoolRole(context.Context, string, string, string, string) error
	CreateSchoolInvitation(context.Context, string, string, identity.InvitationInput, string) (identity.Invitation, error)
	SchoolInvitations(context.Context, string, string, string, string) (identity.InvitationPage, error)
	RevokeSchoolInvitation(context.Context, string, string, string, string) error
	AcceptInvitation(context.Context, string, string, string) error
	Logout(context.Context, string, string) error
	Ready(context.Context) error
	Signup(context.Context, string, string, string) (string, error)
	VerifyEmail(context.Context, string, string) error
	LoginChallenge(context.Context, string) (string, error)
	VerifyPassword(context.Context, string, string, string) (string, bool, bool, error)
	VerifyTOTP(context.Context, string, string, string) (string, error)
	BeginRequiredMFAEnrollment(context.Context, string) (string, string, error)
	CompleteRequiredMFAEnrollment(context.Context, string, string, string) (string, error)
	EnrollMFA(context.Context, string) (string, string, error)
	ConfirmMFA(context.Context, string, string, string) error
	DisableMFA(context.Context, string, string) error
	GenerateRecoveryCodes(context.Context, string, string) ([]string, error)
	RecoverAccount(context.Context, string, string, string, string) error
	BootstrapOperator(context.Context, string, string, string) (string, error)
}

type problem struct {
	Type      string       `json:"type"`
	Title     string       `json:"title"`
	Status    int          `json:"status"`
	Detail    string       `json:"detail"`
	Instance  string       `json:"instance"`
	RequestID string       `json:"requestId"`
	Errors    []fieldIssue `json:"errors,omitempty"`
}
type fieldIssue struct {
	Field string `json:"field"`
	Code  string `json:"code"`
}
type requestKey struct{}

func NewHandler(service Backend, origin string, logger *slog.Logger) (http.Handler, error) {
	return NewHandlerWithOptions(service, origin, logger, HandlerOptions{})
}

type HandlerOptions struct {
	Environment       string
	EnableAuthTesting bool
}

func NewHandlerWithOptions(service Backend, origin string, logger *slog.Logger, options HandlerOptions) (http.Handler, error) {
	if options.EnableAuthTesting && options.Environment != "shared-development" {
		return nil, errors.New("auth testing can only be enabled when APP_ENV is shared-development")
	}

	u, err := url.Parse(origin)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHostname(u.Hostname()))) {
		return nil, errors.New("APP_ORIGIN must be an HTTPS origin or an HTTP loopback origin without path")
	}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			id := identifier.New()
			w.Header().Set("X-Request-ID", id)
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			ctx, cancel := context.WithTimeout(context.WithValue(r.Context(), requestKey{}, id), 5*time.Second)
			defer cancel()
			r = r.WithContext(ctx)
			sw := &statusWriter{ResponseWriter: w, status: 200}
			defer func() {
				if recover() != nil {
					writeProblem(sw, r, 500)
				}
				route := chi.RouteContext(r.Context()).RoutePattern()
				if route == "" {
					route = "unmatched"
				}
				logger.Info("http request", "request_id", id, "route", route, "status", sw.status, "duration_ms", time.Since(start).Milliseconds())
			}()
			next.ServeHTTP(sw, r)
		})
	})
	// Most staged identity flows remain unavailable; shared-development may opt
	// into only the login and required-MFA flow for test accounts.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if (strings.HasPrefix(r.URL.Path, "/api/v1/auth/") &&
				!(options.EnableAuthTesting && isAuthTestingRoute(r.Method, r.URL.Path))) ||
				r.URL.Path == "/api/v1/bootstrap/operator" {
				writeProblem(w, r, http.StatusServiceUnavailable)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) { writeProblem(w, r, 404) })
	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) { writeProblem(w, r, 405) })

	// Health endpoints (no auth)
	r.Get("/health/live", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := service.Ready(ctx); err != nil {
			writeProblem(w, r, 503)
			return
		}
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})

	// Auth endpoints (no session cookie required)
	r.Post("/api/v1/auth/signup", func(w http.ResponseWriter, r *http.Request) {
		var req SignupRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Email == "" || req.Password == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "email", Code: "required"}, fieldIssue{Field: "password", Code: "required"})
			return
		}
		if len(req.Password) < 8 || len(req.Password) > 128 {
			writeProblem(w, r, 422, fieldIssue{Field: "password", Code: "invalid_length"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		_, err := service.Signup(r.Context(), req.Email, req.Password, id)
		respond(w, r, SignupResponse{Accepted: err == nil}, err)
	})

	r.Post("/api/v1/auth/verify-email", func(w http.ResponseWriter, r *http.Request) {
		var req VerifyEmailRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Token == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "token", Code: "required"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		err := service.VerifyEmail(r.Context(), req.Token, id)
		respond(w, r, nil, err)
	})

	r.Post("/api/v1/auth/invitations/accept", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
		var req InvitationAcceptanceRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Token == "" || req.Password == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "token", Code: "required"}, fieldIssue{Field: "password", Code: "required"})
			return
		}
		if len(req.Password) > 128 {
			writeProblem(w, r, 422, fieldIssue{Field: "password", Code: "invalid_length"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		if err := service.AcceptInvitation(r.Context(), req.Token, req.Password, id); err != nil {
			respond(w, r, nil, err)
			return
		}
		respond(w, r, InvitationAcceptanceResponse{Accepted: true}, nil)
	})

	r.Post("/api/v1/auth/login/challenge", func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Email == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "email", Code: "required"})
			return
		}
		challengeToken, err := service.LoginChallenge(r.Context(), req.Email)
		respond(w, r, LoginChallengeResponse{ChallengeToken: challengeToken}, err)
	})

	r.Post("/api/v1/auth/login/verify", func(w http.ResponseWriter, r *http.Request) {
		var req LoginVerifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.ChallengeToken == "" || req.Password == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "challengeToken", Code: "required"}, fieldIssue{Field: "password", Code: "required"})
			return
		}
		if len(req.Password) > 128 {
			writeProblem(w, r, 422, fieldIssue{Field: "password", Code: "invalid_length"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		sessionToken, mfaRequired, enrollmentRequired, err := service.VerifyPassword(r.Context(), req.ChallengeToken, req.Password, id)
		if err != nil {
			respond(w, r, nil, err)
			return
		}
		if mfaRequired {
			respond(w, r, LoginVerifyResponse{MFARequired: true, MFAEnrollmentRequired: enrollmentRequired, MFAChallengeToken: req.ChallengeToken}, nil)
			return
		}
		// Set session cookie
		http.SetCookie(w, &http.Cookie{Name: CookieName, Value: sessionToken, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(8 * time.Hour / time.Second)})
		respond(w, r, LoginVerifyResponse{MFARequired: false}, nil)
	})

	r.Post("/api/v1/auth/mfa/verify", func(w http.ResponseWriter, r *http.Request) {
		var req TOTPVerifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.ChallengeToken == "" || req.Code == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "challengeToken", Code: "required"}, fieldIssue{Field: "code", Code: "required"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		sessionToken, err := service.VerifyTOTP(r.Context(), req.ChallengeToken, req.Code, id)
		if err != nil {
			respond(w, r, nil, err)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: CookieName, Value: sessionToken, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(8 * time.Hour / time.Second)})
		respond(w, r, LoginVerifyResponse{MFARequired: false}, nil)
	})

	// Required-role first enrollment is authorized by the password-verified
	// challenge and returns no session until the authenticator code is confirmed.
	r.Post("/api/v1/auth/mfa/enrollment", func(w http.ResponseWriter, r *http.Request) {
		var req MFAEnrollmentRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.ChallengeToken == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "challengeToken", Code: "required"})
			return
		}
		secret, setupURI, err := service.BeginRequiredMFAEnrollment(r.Context(), req.ChallengeToken)
		respond(w, r, EnrollMFAResponse{Secret: secret, SetupURI: setupURI}, err)
	})

	r.Post("/api/v1/auth/mfa/enrollment/confirm", func(w http.ResponseWriter, r *http.Request) {
		var req MFAEnrollmentConfirmRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.ChallengeToken == "" || req.Code == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "challengeToken", Code: "required"}, fieldIssue{Field: "code", Code: "required"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		sessionToken, err := service.CompleteRequiredMFAEnrollment(r.Context(), req.ChallengeToken, req.Code, id)
		if err != nil {
			respond(w, r, nil, err)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: CookieName, Value: sessionToken, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(8 * time.Hour / time.Second)})
		respond(w, r, LoginVerifyResponse{MFARequired: false}, nil)
	})

	// Authenticated endpoints (require session cookie)
	r.Group(func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				token := sessionToken(r)
				if token == "" {
					writeProblem(w, r, 401)
					return
				}
				next.ServeHTTP(w, r)
			})
		})

		r.Get("/api/v1/me", func(w http.ResponseWriter, r *http.Request) {
			v, err := service.Me(r.Context(), sessionToken(r))
			respond(w, r, v, err)
		})

		r.Get("/api/v1/me/schools", func(w http.ResponseWriter, r *http.Request) {
			v, err := service.Schools(r.Context(), sessionToken(r), r.URL.Query().Get("limit"), r.URL.Query().Get("cursor"))
			respond(w, r, v, err)
		})

		r.Get("/api/v1/schools/{schoolId}", func(w http.ResponseWriter, r *http.Request) {
			v, err := service.School(r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"))
			respond(w, r, v, err)
		})

		r.Get("/api/v1/schools/{schoolId}/role-permissions", func(w http.ResponseWriter, r *http.Request) {
			v, err := service.SchoolRolePermissions(r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"))
			respond(w, r, v, err)
		})

		r.Get("/api/v1/schools/{schoolId}/roles", func(w http.ResponseWriter, r *http.Request) {
			v, err := service.SchoolRoles(r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"))
			respond(w, r, v, err)
		})

		r.Post("/api/v1/schools/{schoolId}/roles", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			var req authorization.Input
			if err := decodeJSON(w, r, &req); err != nil {
				writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
				return
			}
			requestID, _ := r.Context().Value(requestKey{}).(string)
			role, err := service.CreateSchoolRole(r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"), req, requestID)
			if err != nil {
				respond(w, r, nil, err)
				return
			}
			writeJSON(w, http.StatusCreated, role)
		})

		r.Put("/api/v1/schools/{schoolId}/roles/{roleId}", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			var req authorization.Input
			if err := decodeJSON(w, r, &req); err != nil {
				writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
				return
			}
			requestID, _ := r.Context().Value(requestKey{}).(string)
			role, err := service.UpdateSchoolRole(
				r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"), chi.URLParam(r, "roleId"), req, requestID,
			)
			respond(w, r, role, err)
		})

		r.Delete("/api/v1/schools/{schoolId}/roles/{roleId}", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			requestID, _ := r.Context().Value(requestKey{}).(string)
			err := service.RevokeSchoolRole(
				r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"), chi.URLParam(r, "roleId"), requestID,
			)
			if err != nil {
				respond(w, r, nil, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})

		r.Get("/api/v1/schools/{schoolId}/invitations", func(w http.ResponseWriter, r *http.Request) {
			page, err := service.SchoolInvitations(
				r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"),
				r.URL.Query().Get("limit"), r.URL.Query().Get("cursor"),
			)
			respond(w, r, page, err)
		})

		r.Post("/api/v1/schools/{schoolId}/invitations", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			var req identity.InvitationInput
			if err := decodeJSON(w, r, &req); err != nil {
				writeProblem(w, r, http.StatusUnprocessableEntity, fieldIssue{Field: "body", Code: "invalid_json"})
				return
			}
			if req.Email == "" || req.RoleID == "" {
				issues := make([]fieldIssue, 0, 2)
				if req.Email == "" {
					issues = append(issues, fieldIssue{Field: "email", Code: "required"})
				}
				if req.RoleID == "" {
					issues = append(issues, fieldIssue{Field: "roleId", Code: "required"})
				}
				writeProblem(w, r, http.StatusUnprocessableEntity, issues...)
				return
			}
			requestID, _ := r.Context().Value(requestKey{}).(string)
			invitation, err := service.CreateSchoolInvitation(
				r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"), req, requestID,
			)
			if err != nil {
				respond(w, r, nil, err)
				return
			}
			writeJSON(w, http.StatusCreated, invitation)
		})

		r.Delete("/api/v1/schools/{schoolId}/invitations/{invitationId}", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			requestID, _ := r.Context().Value(requestKey{}).(string)
			err := service.RevokeSchoolInvitation(
				r.Context(), sessionToken(r), chi.URLParam(r, "schoolId"), chi.URLParam(r, "invitationId"), requestID,
			)
			if err != nil {
				respond(w, r, nil, err)
				return
			}
			w.WriteHeader(http.StatusNoContent)
		})

		r.Post("/api/v1/auth/mfa/enroll", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			token := sessionToken(r)
			secret, setupURI, err := service.EnrollMFA(r.Context(), token)
			respond(w, r, EnrollMFAResponse{Secret: secret, SetupURI: setupURI}, err)
		})

		r.Post("/api/v1/auth/mfa/confirm", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			var req TOTPConfirmRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
				return
			}
			if req.Code == "" {
				writeProblem(w, r, 422, fieldIssue{Field: "code", Code: "required"})
				return
			}
			token := sessionToken(r)
			id, _ := r.Context().Value(requestKey{}).(string)
			err := service.ConfirmMFA(r.Context(), token, req.Code, id)
			respond(w, r, nil, err)
		})

		r.Delete("/api/v1/auth/mfa", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			token := sessionToken(r)
			id, _ := r.Context().Value(requestKey{}).(string)
			err := service.DisableMFA(r.Context(), token, id)
			respond(w, r, nil, err)
		})

		r.Post("/api/v1/auth/recovery-codes", func(w http.ResponseWriter, r *http.Request) {
			if !validSessionCSRF(r, origin) {
				writeProblem(w, r, http.StatusForbidden)
				return
			}
			token := sessionToken(r)
			id, _ := r.Context().Value(requestKey{}).(string)
			codes, err := service.GenerateRecoveryCodes(r.Context(), token, id)
			respond(w, r, RecoveryCodesResponse{Codes: codes}, err)
		})
	})

	// Logout (idempotent, works with or without session cookie)
	r.Delete("/api/v1/session", func(w http.ResponseWriter, r *http.Request) {
		token := sessionToken(r)
		if r.Header.Get("Origin") != origin || (token != "" && subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(identity.CSRFToken(token))) != 1) {
			writeProblem(w, r, 403)
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		if err := service.Logout(r.Context(), token, id); err != nil {
			respond(w, r, nil, err)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: CookieName, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1, Expires: time.Unix(1, 0)})
		w.WriteHeader(204)
	})

	// Recovery (no session required)
	r.Post("/api/v1/auth/recover", func(w http.ResponseWriter, r *http.Request) {
		var req RecoverRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Email == "" || req.RecoveryCode == "" || req.NewPassword == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "email", Code: "required"}, fieldIssue{Field: "recoveryCode", Code: "required"}, fieldIssue{Field: "newPassword", Code: "required"})
			return
		}
		if len(req.NewPassword) < 8 || len(req.NewPassword) > 128 {
			writeProblem(w, r, 422, fieldIssue{Field: "newPassword", Code: "invalid_length"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		err := service.RecoverAccount(r.Context(), req.Email, req.RecoveryCode, req.NewPassword, id)
		respond(w, r, nil, err)
	})

	// Operator bootstrap (no auth, but only works once)
	r.Post("/api/v1/bootstrap/operator", func(w http.ResponseWriter, r *http.Request) {
		var req BootstrapRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeProblem(w, r, 422, fieldIssue{Field: "body", Code: "invalid_json"})
			return
		}
		if req.Email == "" || req.Password == "" {
			writeProblem(w, r, 422, fieldIssue{Field: "email", Code: "required"}, fieldIssue{Field: "password", Code: "required"})
			return
		}
		id, _ := r.Context().Value(requestKey{}).(string)
		userID, err := service.BootstrapOperator(r.Context(), req.Email, req.Password, id)
		respond(w, r, BootstrapResponse{UserID: userID}, err)
	})

	return r, nil
}

func isAuthTestingRoute(method, path string) bool {
	if method != http.MethodPost {
		return false
	}
	switch path {
	case "/api/v1/auth/login/challenge",
		"/api/v1/auth/login/verify",
		"/api/v1/auth/mfa/verify",
		"/api/v1/auth/mfa/enrollment",
		"/api/v1/auth/mfa/enrollment/confirm":
		return true
	default:
		return false
	}
}

func isLoopbackHostname(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func sessionToken(r *http.Request) string {
	var token string
	count := 0
	for _, c := range r.Cookies() {
		if c.Name == CookieName {
			token = c.Value
			count++
		}
	}
	if count != 1 {
		return ""
	}
	return token
}

func validSessionCSRF(r *http.Request, origin string) bool {
	token := sessionToken(r)
	return token != "" &&
		r.Header.Get("Origin") == origin &&
		subtle.ConstantTimeCompare([]byte(r.Header.Get("X-CSRF-Token")), []byte(identity.CSRFToken(token))) == 1
}

func respond(w http.ResponseWriter, r *http.Request, v any, err error) {
	if err == nil {
		writeJSON(w, 200, v)
		return
	}
	status := 500
	switch {
	case errors.Is(err, identity.ErrUnauthenticated), errors.Is(err, identity.ErrRecentAuthenticationRequired):
		status = 401
	case errors.Is(err, identity.ErrInvalidCredentials):
		status = 401
	case errors.Is(err, identity.ErrRateLimited):
		status = 429
	case errors.Is(err, identity.ErrVerificationFailed):
		status = 400
	case errors.Is(err, identity.ErrMFARequired):
		status = 400
	case errors.Is(err, identity.ErrMFANotEnrolled):
		status = 400
	case errors.Is(err, identity.ErrMFAAlreadyEnabled):
		status = 409
	case errors.Is(err, identity.ErrInvalidRecoveryCode):
		status = 400
	case errors.Is(err, identity.ErrInvalidEmail):
		writeProblem(w, r, 422, fieldIssue{Field: "email", Code: "invalid_value"})
		return
	case errors.Is(err, identity.ErrInvalidPassword):
		writeProblem(w, r, 422, fieldIssue{Field: "password", Code: "invalid_length"})
		return
	case errors.Is(err, identity.ErrBootstrapComplete):
		status = 409
	case errors.Is(err, identity.ErrInvitationNotFound):
		status = 404
	case errors.Is(err, tenancy.ErrNotFound):
		status = 404
	case errors.Is(err, tenancy.ErrMembershipExists):
		status = 409
	case errors.Is(err, tenancy.ErrValidation):
		status = 422
	case errors.Is(err, authorization.ErrForbidden):
		status = 403
	case errors.Is(err, authorization.ErrConflict):
		status = 409
	case errors.Is(err, authorization.ErrNotFound):
		status = 404
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		status = 503
	default:
		var pgerr *pgconn.PgError
		var neterr net.Error
		if errors.As(err, &neterr) {
			status = 503
		} else if errors.As(err, &pgerr) && (pgerr.Code == "53300" || pgerr.Code == "57P01" || pgerr.Code == "55P03" || pgerr.Code == "57014") {
			status = 503
		}
	}
	var validation *tenancy.ValidationError
	if errors.As(err, &validation) {
		writeProblem(w, r, status, fieldIssue{Field: validation.Field, Code: "invalid_value"})
		return
	}
	var roleValidation *authorization.ValidationError
	if errors.As(err, &roleValidation) {
		writeProblem(w, r, http.StatusUnprocessableEntity, fieldIssue{Field: roleValidation.Field, Code: "invalid_value"})
		return
	}
	writeProblem(w, r, status)
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("request must contain one JSON value")
	}
	return nil
}

func writeProblem(w http.ResponseWriter, r *http.Request, status int, issues ...fieldIssue) {
	id, _ := r.Context().Value(requestKey{}).(string)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(problem{Type: "about:blank", Title: http.StatusText(status), Status: status, Detail: http.StatusText(status), Instance: "urn:request:" + id, RequestID: id, Errors: issues})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (w *statusWriter) WriteHeader(status int) {
	if w.wrote {
		return
	}
	w.status = status
	w.wrote = true
	w.ResponseWriter.WriteHeader(status)
}
func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}
