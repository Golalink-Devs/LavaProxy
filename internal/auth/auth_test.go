package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func serveAuthenticatedRequest(password string) *httptest.ResponseRecorder {
	router := gin.New()
	router.GET("/v4/info", CheckAuth(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/v4/info", nil)
	req.Header.Set("Authorization", password)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, req)
	return recorder
}

func TestProxyAuth(t *testing.T) {
	const success = `{"status":"ok","code":"success","message":"Login success"}`

	for _, test := range []struct {
		name           string
		password       string
		upstreamStatus int
		upstreamBody   string
		wantStatus     int
	}{
		{"registered token", "registered-client-token", http.StatusOK, success, http.StatusNoContent},
		{"literal Bearer prefix", "Bearer literal-token", http.StatusOK, success, http.StatusNoContent},
		{"missing token", "", 0, "", http.StatusUnauthorized},
		{"unknown token", "unknown", http.StatusUnauthorized, `{"code":"unauthorized"}`, http.StatusUnauthorized},
		{"rate limited", "registered-client-token", http.StatusTooManyRequests, success, http.StatusUnauthorized},
		{"redirect", "registered-client-token", http.StatusTemporaryRedirect, "", http.StatusUnauthorized},
		{"backend failure", "registered-client-token", http.StatusInternalServerError, success, http.StatusUnauthorized},
		{"missing code", "registered-client-token", http.StatusOK, `{"status":"ok"}`, http.StatusUnauthorized},
		{"failed status", "registered-client-token", http.StatusOK, `{"status":"error","code":"success"}`, http.StatusUnauthorized},
		{"legacy payload", "registered-client-token", http.StatusOK, `{"success":true}`, http.StatusUnauthorized},
		{"malformed payload", "registered-client-token", http.StatusOK, success + "{", http.StatusUnauthorized},
		{"oversized payload", "registered-client-token", http.StatusOK, success + strings.Repeat(" ", maxProxyAuthResponseSize), http.StatusUnauthorized},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if test.upstreamStatus == 0 {
					t.Error("ProxyAuth was contacted without a client password")
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				if r.Method != http.MethodPost || r.URL.Path != "/auth/auth" {
					t.Errorf("unexpected auth request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
					return
				}
				if got := r.Header.Get("Authorization"); got != test.password {
					t.Errorf("Authorization = %q, want %q", got, test.password)
				}
				if body, err := io.ReadAll(r.Body); err != nil || len(body) != 0 {
					t.Errorf("expected an empty request body, got %q (err: %v)", body, err)
				}
				if test.upstreamStatus == http.StatusTemporaryRedirect {
					w.Header().Set("Location", "/redirected")
				}
				w.WriteHeader(test.upstreamStatus)
				io.WriteString(w, test.upstreamBody)
			}))
			defer server.Close()

			t.Setenv("AUTH_MODE", "proxyauth")
			t.Setenv("AUTH_URL", server.URL+"/auth/auth")
			t.Setenv("AUTH_KEY", "")

			if got := serveAuthenticatedRequest(test.password).Code; got != test.wantStatus {
				t.Fatalf("status = %d, want %d", got, test.wantStatus)
			}
		})
	}
}

func TestLegacyAuth(t *testing.T) {
	const password = "client:abcdefghij"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Content-Type") != "application/json" {
			t.Error("expected a JSON POST")
		}
		var body RequestBody
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode auth request: %v", err)
		}
		if body.Authorization != "Bearer service-key" || body.Password != password {
			t.Errorf("unexpected auth request: %+v", body)
		}
		io.WriteString(w, `{"success":true}`)
	}))
	defer server.Close()

	t.Setenv("AUTH_MODE", "")
	t.Setenv("AUTH_URL", server.URL)
	t.Setenv("AUTH_KEY", "service-key")

	if got := serveAuthenticatedRequest(password).Code; got != http.StatusNoContent {
		t.Errorf("valid password status = %d, want %d", got, http.StatusNoContent)
	}
	if got := serveAuthenticatedRequest("wrong-format").Code; got != http.StatusUnauthorized {
		t.Errorf("invalid password status = %d, want %d", got, http.StatusUnauthorized)
	}
}
