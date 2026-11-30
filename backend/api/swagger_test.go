package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSwaggerRoutes(t *testing.T) {
	handler := WithSwaggerUI(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))

	tests := []struct {
		name        string
		method      string
		path        string
		status      int
		contentType string
		bodyPart    string
	}{
		{name: "docs", method: http.MethodGet, path: "/docs", status: http.StatusOK, contentType: "text/html", bodyPart: "SwaggerUIBundle"},
		{name: "spec", method: http.MethodGet, path: "/openapi.yaml", status: http.StatusOK, contentType: "application/yaml", bodyPart: "openapi: 3.1.0"},
		{name: "other route passes through", method: http.MethodGet, path: "/health/live", status: http.StatusAccepted},
		{name: "docs reject other methods", method: http.MethodPost, path: "/docs", status: http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, req)

			if recorder.Code != tt.status {
				t.Fatalf("status = %d, want %d", recorder.Code, tt.status)
			}
			if tt.contentType != "" && !strings.HasPrefix(recorder.Header().Get("Content-Type"), tt.contentType) {
				t.Fatalf("Content-Type = %q, want prefix %q", recorder.Header().Get("Content-Type"), tt.contentType)
			}
			if tt.bodyPart != "" && !strings.Contains(recorder.Body.String(), tt.bodyPart) {
				t.Fatalf("response does not contain %q", tt.bodyPart)
			}
		})
	}
}
