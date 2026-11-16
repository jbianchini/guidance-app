package mobile

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestPairingRequiresLocalSetupAndOneUseCode(t *testing.T) {
	dir := t.TempDir()
	gateway, err := Open(dir, "https://192.168.1.35:8443")
	if err != nil {
		t.Fatal(err)
	}
	app := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) })
	setup := gateway.Local(app)
	mobile := gateway.Remote(app)

	request := func(handler http.Handler, method, path, origin, token string, body io.Reader) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://127.0.0.1:8080"+path, body)
		r.RemoteAddr = "127.0.0.1:12345"
		r.Header.Set("Origin", origin)
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	const origin = "http://127.0.0.1:8080"

	if got := request(setup, "POST", "/mobile/setup", "https://other.example", "", nil); got.Code != 404 {
		t.Fatalf("cross-origin setup status %d", got.Code)
	}
	if got := request(setup, "POST", "/mobile/setup", origin, "", nil); got.Code != 200 ||
		!strings.Contains(got.Body.String(), "data:image/png;base64,") {
		t.Fatalf("setup did not return QR, status %d", got.Code)
	}
	code := gateway.code
	pair := func(code string) *httptest.ResponseRecorder {
		return request(mobile, "POST", "/mobile/pair", "", "", strings.NewReader(`{"code":"`+code+`"}`))
	}
	gateway.expires = time.Now().Add(-time.Second)
	if got := pair(code); got.Code != 401 {
		t.Fatalf("expired code accepted, status %d", got.Code)
	}
	request(setup, "POST", "/mobile/setup", origin, "", nil)
	code = gateway.code
	paired := pair(code)
	if paired.Code != 200 {
		t.Fatalf("pair status %d: %s", paired.Code, paired.Body)
	}
	token := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(paired.Body.String()), `{"token":"`), `"}`)
	if got := pair(code); got.Code != 401 {
		t.Fatalf("reused code accepted, status %d", got.Code)
	}
	if got := request(mobile, "GET", "/api/sessions", "", "", nil); got.Code != 401 {
		t.Fatalf("missing credential accepted, status %d", got.Code)
	}

	reopened, err := Open(dir, gateway.address)
	if err != nil || reopened.fingerprint != gateway.fingerprint {
		t.Fatalf("identity did not survive restart: %v", err)
	}
	mobile = reopened.Remote(app)
	if got := request(mobile, "GET", "/api/sessions", "", token, nil); got.Code != 204 {
		t.Fatalf("stored credential rejected, status %d", got.Code)
	}
	if got := request(reopened.Local(app), "POST", "/mobile/revoke", origin, "", nil); got.Code != 303 {
		t.Fatalf("revoke status %d", got.Code)
	}
	if got := request(mobile, "GET", "/api/sessions", "", token, nil); got.Code != 401 {
		t.Fatalf("revoked credential accepted, status %d", got.Code)
	}
}
