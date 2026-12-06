package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"schoolos.local/backend/internal/modules/authorization"
	"schoolos.local/backend/internal/modules/identity"
	"schoolos.local/backend/internal/modules/tenancy"
	"strings"
	"testing"
	"time"
)

type fakeBackend struct {
	err                    error
	loggedOut              bool
	challengeToken         string
	sessionToken           string
	mfaRequired            bool
	enrollmentRequired     bool
	loginChallengeCalled   bool
	verifyPasswordCalled   bool
	verifyTOTPCalled       bool
	beginEnrollmentCalled  bool
	completeEnrollmentCall bool
}

func (f *fakeBackend) Me(context.Context, string) (Me, error) { return Me{}, f.err }
func (f *fakeBackend) Schools(context.Context, string, string, string) (tenancy.Page, error) {
	return tenancy.Page{}, f.err
}
func (f *fakeBackend) School(context.Context, string, string) (tenancy.School, error) {
	return tenancy.School{}, f.err
}
func (f *fakeBackend) SchoolRolePermissions(context.Context, string, string) ([]authorization.Permission, error) {
	return nil, f.err
}
func (f *fakeBackend) SchoolRoles(context.Context, string, string) ([]authorization.Role, error) {
	return nil, f.err
}
func (f *fakeBackend) CreateSchoolRole(context.Context, string, string, authorization.Input, string) (authorization.Role, error) {
	return authorization.Role{}, f.err
}
func (f *fakeBackend) UpdateSchoolRole(context.Context, string, string, string, authorization.Input, string) (authorization.Role, error) {
	return authorization.Role{}, f.err
}
func (f *fakeBackend) RevokeSchoolRole(context.Context, string, string, string, string) error {
	return f.err
}
func (f *fakeBackend) CreateSchoolInvitation(context.Context, string, string, identity.InvitationInput, string) (identity.Invitation, error) {
	return identity.Invitation{}, f.err
}
func (f *fakeBackend) SchoolInvitations(context.Context, string, string, string, string) (identity.InvitationPage, error) {
	return identity.InvitationPage{}, f.err
}
func (f *fakeBackend) RevokeSchoolInvitation(context.Context, string, string, string, string) error {
	return f.err
}
func (f *fakeBackend) AcceptInvitation(context.Context, string, string, string) error { return f.err }
func (f *fakeBackend) Logout(context.Context, string, string) error                   { f.loggedOut = true; return f.err }
func (f *fakeBackend) Ready(context.Context) error                                    { return f.err }
func (f *fakeBackend) Signup(context.Context, string, string, string) (string, error) {
	return "", f.err
}
func (f *fakeBackend) VerifyEmail(context.Context, string, string) error { return f.err }
func (f *fakeBackend) LoginChallenge(context.Context, string) (string, error) {
	f.loginChallengeCalled = true
	return f.challengeToken, f.err
}
func (f *fakeBackend) VerifyPassword(context.Context, string, string, string) (string, bool, bool, error) {
	f.verifyPasswordCalled = true
	return f.sessionToken, f.mfaRequired, f.enrollmentRequired, f.err
}
func (f *fakeBackend) VerifyTOTP(context.Context, string, string, string) (string, error) {
	f.verifyTOTPCalled = true
	return f.sessionToken, f.err
}
func (f *fakeBackend) BeginRequiredMFAEnrollment(context.Context, string) (string, string, error) {
	f.beginEnrollmentCalled = true
	return "test-secret", "otpauth://test", f.err
}
func (f *fakeBackend) CompleteRequiredMFAEnrollment(context.Context, string, string, string) (string, error) {
	f.completeEnrollmentCall = true
	return f.sessionToken, f.err
}
func (f *fakeBackend) EnrollMFA(context.Context, string) (string, string, error) {
	return "", "", f.err
}
func (f *fakeBackend) ConfirmMFA(context.Context, string, string, string) error { return f.err }
func (f *fakeBackend) DisableMFA(context.Context, string, string) error         { return f.err }
func (f *fakeBackend) GenerateRecoveryCodes(context.Context, string, string) ([]string, error) {
	return nil, f.err
}
func (f *fakeBackend) RecoverAccount(context.Context, string, string, string, string) error {
	return f.err
}
func (f *fakeBackend) BootstrapOperator(context.Context, string, string, string) (string, error) {
	return "", f.err
}

func TestErrorsAndLogRedaction(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
	}{{identity.ErrUnauthenticated, 401}, {identity.ErrRecentAuthenticationRequired, 401}, {authorization.ErrForbidden, 403}, {tenancy.ErrNotFound, 404}, {tenancy.ErrValidation, 422}, {&authorization.ValidationError{Field: "permissions"}, 422}, {errors.New("secret postgres password"), 500}, {context.DeadlineExceeded, 503}} {
		var logs bytes.Buffer
		h, err := NewHandler(&fakeBackend{err: tc.err}, "https://school.example", slog.New(slog.NewJSONHandler(&logs, nil)))
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest("GET", "/api/v1/me?secret=sensitive", nil)
		r.Header.Set("Authorization", "secret")
		r.AddCookie(&http.Cookie{Name: CookieName, Value: "sensitive"})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tc.status || w.Header().Get("Content-Type") != "application/problem+json" || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Referrer-Policy") != "no-referrer" {
			t.Fatal(w.Code, w.Body.String())
		}
		if strings.Contains(logs.String(), "sensitive") || strings.Contains(w.Body.String(), "password") {
			t.Fatal("secret leak")
		}
	}
}

func TestLoginResponseNeverSerializesSessionCredential(t *testing.T) {
	body, err := json.Marshal(LoginVerifyResponse{MFARequired: false})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "sessionToken") {
		t.Fatalf("response exposed a session credential: %s", body)
	}
}

func TestHandlerOriginAllowsOnlyHTTPSOrLoopbackHTTP(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	for _, origin := range []string{"https://school.example", "http://localhost:3000", "http://127.0.0.1:3000", "http://[::1]:3000"} {
		if _, err := NewHandler(&fakeBackend{}, origin, logger); err != nil {
			t.Fatalf("rejected supported origin %q: %v", origin, err)
		}
	}
	for _, origin := range []string{"http://school.example", "http://localhost.evil:3000", "https://school.example/path"} {
		if _, err := NewHandler(&fakeBackend{}, origin, logger); err == nil {
			t.Fatalf("accepted unsafe origin %q", origin)
		}
	}
}

func TestLogoutCSRF(t *testing.T) {
	for _, tc := range []struct {
		name, origin, token, csrf string
		want                      int
	}{{"missing origin", "", "token", "", 403}, {"foreign origin", "https://evil.example", "token", identity.CSRFToken("token"), 403}, {"missing csrf", "https://school.example", "token", "", 403}, {"wrong csrf", "https://school.example", "token", "bad", 403}, {"valid", "https://school.example", "token", identity.CSRFToken("token"), 204}, {"absent cookie", "https://school.example", "", "", 204}} {
		t.Run(tc.name, func(t *testing.T) {
			f := &fakeBackend{}
			h, _ := NewHandler(f, "https://school.example", slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
			r := httptest.NewRequest("DELETE", "/api/v1/session", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("X-CSRF-Token", tc.csrf)
			if tc.token != "" {
				r.AddCookie(&http.Cookie{Name: CookieName, Value: tc.token})
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatal(w.Code)
			}
			if tc.want == 204 {
				cookies := w.Result().Cookies()
				if len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].Domain != "" || cookies[0].Path != "/" || cookies[0].MaxAge != -1 {
					t.Fatal("unsafe expiry cookie")
				}
			} else if f.loggedOut {
				t.Fatal("CSRF bypass")
			}
		})
	}
}

func TestUnreviewedIdentityFlowsAreUnavailable(t *testing.T) {
	h, err := NewHandler(&fakeBackend{}, "https://school.example", slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"signup", "verify-email", "invitations/accept", "login/challenge", "login/verify", "mfa/verify", "mfa/enroll", "mfa/confirm", "mfa/enrollment", "mfa/enrollment/confirm", "mfa", "recovery-codes", "recover"} {
		for _, method := range []string{http.MethodPost, http.MethodDelete} {
			r := httptest.NewRequest(method, "/api/v1/auth/"+path, strings.NewReader(`{}`))
			r.AddCookie(&http.Cookie{Name: CookieName, Value: "present"})
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != 503 || w.Header().Get("Set-Cookie") != "" {
				t.Fatalf("unguarded %s %s: %d", method, path, w.Code)
			}
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "/api/v1/bootstrap/operator", strings.NewReader(`{}`)))
	if w.Code != 503 {
		t.Fatal("public operator bootstrap enabled")
	}
}

func TestRequiredMFAEnrollmentHandlersAreStillGloballyGated(t *testing.T) {
	backend := &fakeBackend{}
	h, err := NewHandler(backend, "https://school.example", slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path string
		body string
	}{
		{"/api/v1/auth/mfa/enrollment", `{"challengeToken":"challenge"}`},
		{"/api/v1/auth/mfa/enrollment/confirm", `{"challengeToken":"challenge","code":"123456"}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, tc.path, strings.NewReader(tc.body)))
			if w.Code != http.StatusServiceUnavailable || len(w.Result().Cookies()) != 0 {
				t.Fatalf("gated identity route response = %d %v", w.Code, w.Result().Cookies())
			}
			if backend.err != nil || backend.loggedOut {
				t.Fatal("globally gated handler unexpectedly mutated backend state")
			}
		})
	}
}

func TestSharedDevelopmentAuthTestingAllowsOnlyLoginAndRequiredMFA(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	backend := &fakeBackend{
		challengeToken: "test-challenge",
		sessionToken:   "test-session",
		mfaRequired:    true,
	}
	h, err := NewHandlerWithOptions(backend, "https://school.example", logger, HandlerOptions{
		Environment:       "shared-development",
		EnableAuthTesting: true,
	})
	if err != nil {
		t.Fatal(err)
	}

	challenge := httptest.NewRecorder()
	h.ServeHTTP(challenge, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login/challenge", strings.NewReader(`{"email":"teacher@example.test"}`)))
	if challenge.Code != http.StatusOK || !backend.loginChallengeCalled || len(challenge.Result().Cookies()) != 0 {
		t.Fatalf("login challenge = %d, called=%v, cookies=%v", challenge.Code, backend.loginChallengeCalled, challenge.Result().Cookies())
	}

	password := httptest.NewRecorder()
	h.ServeHTTP(password, httptest.NewRequest(http.MethodPost, "/api/v1/auth/login/verify", strings.NewReader(`{"challengeToken":"test-challenge","password":"test-password"}`)))
	if password.Code != http.StatusOK || !backend.verifyPasswordCalled || len(password.Result().Cookies()) != 0 {
		t.Fatalf("MFA-required password verification = %d, called=%v, cookies=%v", password.Code, backend.verifyPasswordCalled, password.Result().Cookies())
	}
	var passwordResult LoginVerifyResponse
	if err := json.NewDecoder(password.Body).Decode(&passwordResult); err != nil {
		t.Fatal(err)
	}
	if !passwordResult.MFARequired || passwordResult.MFAEnrollmentRequired || passwordResult.MFAChallengeToken != "test-challenge" {
		t.Fatalf("MFA challenge response = %#v", passwordResult)
	}

	beginEnrollment := httptest.NewRecorder()
	h.ServeHTTP(beginEnrollment, httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/enrollment", strings.NewReader(`{"challengeToken":"test-challenge"}`)))
	if beginEnrollment.Code != http.StatusOK || !backend.beginEnrollmentCalled || len(beginEnrollment.Result().Cookies()) != 0 {
		t.Fatalf("MFA enrollment start = %d, called=%v, cookies=%v", beginEnrollment.Code, backend.beginEnrollmentCalled, beginEnrollment.Result().Cookies())
	}

	backend.mfaRequired = false
	totp := httptest.NewRecorder()
	h.ServeHTTP(totp, httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/verify", strings.NewReader(`{"challengeToken":"test-challenge","code":"123456"}`)))
	assertSessionCookie(t, totp, backend.verifyTOTPCalled)

	enrollmentConfirm := httptest.NewRecorder()
	h.ServeHTTP(enrollmentConfirm, httptest.NewRequest(http.MethodPost, "/api/v1/auth/mfa/enrollment/confirm", strings.NewReader(`{"challengeToken":"test-challenge","code":"123456"}`)))
	assertSessionCookie(t, enrollmentConfirm, backend.completeEnrollmentCall)

	for _, path := range []string{
		"/api/v1/auth/signup",
		"/api/v1/auth/verify-email",
		"/api/v1/auth/invitations/accept",
		"/api/v1/auth/mfa/enroll",
		"/api/v1/auth/mfa/confirm",
		"/api/v1/auth/recovery-codes",
		"/api/v1/auth/recover",
		"/api/v1/bootstrap/operator",
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`)))
		if w.Code != http.StatusServiceUnavailable || len(w.Result().Cookies()) != 0 {
			t.Errorf("unreleased route %s returned %d and cookies %v", path, w.Code, w.Result().Cookies())
		}
	}
}

func TestAuthTestingRequiresSharedDevelopmentEnvironment(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil))
	for _, environment := range []string{"", "development", "test", "production"} {
		if _, err := NewHandlerWithOptions(&fakeBackend{}, "https://school.example", logger, HandlerOptions{
			Environment:       environment,
			EnableAuthTesting: true,
		}); err == nil {
			t.Errorf("auth testing accepted in APP_ENV=%q", environment)
		}
	}
}

func assertSessionCookie(t *testing.T, response *httptest.ResponseRecorder, backendCalled bool) {
	t.Helper()
	cookies := response.Result().Cookies()
	if response.Code != http.StatusOK || !backendCalled || len(cookies) != 1 {
		t.Fatalf("session issuance = %d, backendCalled=%v, cookies=%v", response.Code, backendCalled, cookies)
	}
	cookie := cookies[0]
	if cookie.Name != CookieName || cookie.Value != "test-session" || !cookie.Secure || !cookie.HttpOnly ||
		cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" || cookie.Domain != "" ||
		cookie.MaxAge != int(8*time.Hour/time.Second) {
		t.Fatalf("unsafe session cookie: %#v", cookie)
	}
}
