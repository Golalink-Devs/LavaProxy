package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestValidate(t *testing.T) {
	oldURL, oldKey := auUrl, auKey
	t.Cleanup(func() { auUrl, auKey = oldURL, oldKey })
	for _, tc := range []struct {
		url, key string
		ok       bool
	}{
		{"http://localhost:8081/auth/verify", "key", true},
		{"https://localhost/prefix/auth/verify", "key", true},
		{"", "key", false},
		{"http://localhost/auth/verify", "", false},
		{"http://localhost/auth", "key", false},
		{"http://localhost/auth/verify/", "key", false},
		{"ftp://localhost/auth/verify", "key", false},
		{"http://localhost/auth/verify?key=secret", "key", false},
	} {
		auUrl, auKey = tc.url, tc.key
		if err := Validate(); (err == nil) != tc.ok {
			t.Errorf("Validate(%q) = %v", tc.url, err)
		}
	}
}

func TestCheckAuth(t *testing.T) {
	oldURL, oldKey := auUrl, auKey
	t.Cleanup(func() { auUrl, auKey = oldURL, oldKey })
	for _, tc := range []struct {
		name, token    string
		upstream, want int
	}{
		{"valid", "  token  ", http.StatusOK, http.StatusNoContent},
		{"invalid", "wrong", http.StatusUnauthorized, http.StatusUnauthorized},
		{"unavailable", "token", http.StatusInternalServerError, http.StatusBadGateway},
		{"missing", "", 0, http.StatusUnauthorized},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.upstream == 0 {
					t.Error("unexpected upstream request")
					return
				}
				if r.Method != http.MethodPost || r.URL.Path != "/auth/verify" || r.Header.Get("X-Admin-Key") != "admin-key" {
					t.Error("wrong request or admin key")
				}
				var body RequestBody
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				expected := tc.token
				if tc.name == "valid" {
					expected = "token"
				}
				if body.Token != expected {
					t.Errorf("token = %q, want %q", body.Token, expected)
				}
				w.WriteHeader(tc.upstream)
				if tc.upstream == http.StatusOK {
					_, _ = w.Write([]byte(`{"success":true,"message":"Login success"}`))
				}
			}))
			defer server.Close()
			auUrl, auKey = server.URL+"/auth/verify", "admin-key"
			router := gin.New()
			router.GET("/", CheckAuth(), func(c *gin.Context) { c.Status(http.StatusNoContent) })
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tc.token)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)
			if w.Code != tc.want {
				t.Errorf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}
