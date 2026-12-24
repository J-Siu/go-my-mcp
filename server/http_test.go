package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	handler := newHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), TypeAuth{})

	cases := []struct {
		path string
		body string
	}{
		{"/healthz", `{"status":"ok"}`},
		{"/readyz", `{"status":"ready"}`},
	}
	for _, c := range cases {
		t.Run(c.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, c.path, nil)
			res := httptest.NewRecorder()
			handler.ServeHTTP(res, req)
			if res.Code != http.StatusOK {
				t.Fatalf("status = %d; want %d", res.Code, http.StatusOK)
			}
			if res.Body.String() != c.body {
				t.Fatalf("body = %q; want %q", res.Body.String(), c.body)
			}
			if res.Header().Get("X-Request-ID") == "" {
				t.Fatal("missing X-Request-ID")
			}
		})
	}
}

func TestHealthEndpointsRemainOutsideMCPAuthentication(t *testing.T) {
	handler := newHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), TypeAuth{Key: "secret"})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("status = %d; want %d", res.Code, http.StatusOK)
	}
}

func TestMCPTrailingSlashInitialize(t *testing.T) {
	handler := newHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/mcp" {
			t.Fatalf("normalized path = %q; want /mcp", r.URL.Path)
		}
		w.WriteHeader(http.StatusNoContent)
	}), TypeAuth{})

	req := httptest.NewRequest(http.MethodPost, "/mcp/?tenant=test", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want %d", res.Code, http.StatusNoContent)
	}
}

func TestRootEndpointInitialize(t *testing.T) {
	handler := newHTTPHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}), TypeAuth{})

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, req)

	if res.Code != http.StatusNoContent {
		t.Fatalf("status = %d; want %d", res.Code, http.StatusNoContent)
	}
}
