package mobile

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/skip2/go-qrcode"
)

type Gateway struct {
	TLS             *tls.Config
	address         string
	fingerprint     string
	credentialsPath string
	mu              sync.Mutex
	code            string
	expires         time.Time
	credentials     map[string]bool
}

func Open(dir, address string) (*Gateway, error) {
	u, err := url.Parse(address)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("mobile address must be an HTTPS origin")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "identity.pem")
	identity, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		identity, err = generateIdentity()
		if err == nil {
			err = os.WriteFile(path, identity, 0600)
		}
	}
	if err != nil {
		return nil, err
	}
	pair, err := tls.X509KeyPair(identity, identity)
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(pair.Certificate[0])
	g := &Gateway{
		TLS:     &tls.Config{Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12},
		address: address, fingerprint: hex.EncodeToString(sum[:]),
		credentialsPath: filepath.Join(dir, "devices.json"), credentials: make(map[string]bool),
	}
	data, err := os.ReadFile(g.credentialsPath)
	if err == nil {
		if err = json.Unmarshal(data, &g.credentials); err != nil || g.credentials == nil {
			return nil, errors.New("invalid mobile credentials file")
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return g, nil
}

func generateIdentity() ([]byte, error) {
	private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "GuideLocal"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.AddDate(10, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &private.PublicKey, private)
	if err != nil {
		return nil, err
	}
	key, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		return nil, err
	}
	return append(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}),
		pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: key})...), nil
}

func randomSecret() string {
	return rand.Text()
}

// Local exposes pairing controls only to the desktop on loopback.
func (g *Gateway) Local(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /mobile/setup", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><meta charset="utf-8"><title>GuideLocal iPhone</title>
<h1>Emparejar iPhone</h1><form method="post"><button>Generar código</button></form>
<form method="post" action="/mobile/revoke"><button>Desvincular todos los dispositivos</button></form>`)
	})
	mux.HandleFunc("POST /mobile/setup", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.code = randomSecret()
		g.expires = time.Now().Add(5 * time.Minute)
		payload, _ := json.Marshal(map[string]string{"address": g.address, "fingerprint": g.fingerprint, "code": g.code})
		png, err := qrcode.Encode(string(payload), qrcode.Medium, 360)
		if err != nil {
			g.code = ""
			http.Error(w, "could not generate QR", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `<!doctype html><meta charset="utf-8"><title>GuideLocal iPhone</title>
<h1>Escaneá este QR con GuideLocal</h1><p>Vence en cinco minutos. Se puede usar una vez.</p>
<img alt="QR de emparejamiento" src="data:image/png;base64,%s"><p><a href="/mobile/setup">Volver</a></p>`, base64.StdEncoding.EncodeToString(png))
	})
	mux.HandleFunc("POST /mobile/revoke", func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		defer g.mu.Unlock()
		if err := g.save(map[string]bool{}); err != nil {
			http.Error(w, "could not revoke devices", http.StatusInternalServerError)
			return
		}
		g.code = ""
		http.Redirect(w, r, "/mobile/setup", http.StatusSeeOther)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/mobile/") {
			next.ServeHTTP(w, r)
			return
		}
		host, _, _ := net.SplitHostPort(r.Host)
		peer, _, _ := net.SplitHostPort(r.RemoteAddr)
		if !net.ParseIP(peer).IsLoopback() || (host != "127.0.0.1" && host != "localhost" && host != "::1") ||
			(r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+r.Host) {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r)
	})
}

func (g *Gateway) Remote(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/mobile/pair" {
			g.pair(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") && !strings.HasPrefix(r.URL.Path, "/ws/") {
			http.NotFound(w, r)
			return
		}
		token, present := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		g.mu.Lock()
		allowed := present && g.credentials[digest(token)]
		g.mu.Unlock()
		if !allowed {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Gateway) pair(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Code string `json:"code"`
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&body) != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.code == "" || time.Now().After(g.expires) || subtle.ConstantTimeCompare([]byte(digest(body.Code)), []byte(digest(g.code))) != 1 {
		http.Error(w, "invalid or expired code", http.StatusUnauthorized)
		return
	}
	token := randomSecret()
	updated := make(map[string]bool, len(g.credentials)+1)
	for k := range g.credentials {
		updated[k] = true
	}
	updated[digest(token)] = true
	if err := g.save(updated); err != nil {
		http.Error(w, "could not store device", http.StatusInternalServerError)
		return
	}
	g.code = ""
	writeJSON(w, map[string]string{"token": token})
}

func (g *Gateway) save(updated map[string]bool) error {
	data, err := json.Marshal(updated)
	if err != nil {
		return err
	}
	tmp := g.credentialsPath + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmp, g.credentialsPath); err != nil {
		return err
	}
	g.credentials = updated
	return nil
}

func digest(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(value)
}
