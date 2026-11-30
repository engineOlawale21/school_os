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
)

type fakeBackend struct {
	err       error
	loggedOut bool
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
func (f *fakeBackend) VerifyEmail(context.Context, string, string) error      { return f.err }
func (f *fakeBackend) LoginChallenge(context.Context, string) (string, error) { return "", f.err }
func (f *fakeBackend) VerifyPassword(context.Context, string, string, string) (string, bool, bool, error) {
	return "", false, false, f.err
}
func (f *fakeBackend) VerifyTOTP(context.Context, string, string, string) (string, error) {
	return "", f.err
}
func (f *fakeBackend) BeginRequiredMFAEnrollment(context.Context, string) (string, string, error) {
	return "", "", f.err
}
func (f *fakeBackend) CompleteRequiredMFAEnrollment(context.Context, string, string, string) (string, error) {
	return "", f.err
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
	}{{identity.ErrUnauthenticated, 401}, {tenancy.ErrNotFound, 404}, {tenancy.ErrValidation, 422}, {&authorization.ValidationError{Field: "permissions"}, 422}, {errors.New("secret postgres password"), 500}, {context.DeadlineExceeded, 503}} {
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
