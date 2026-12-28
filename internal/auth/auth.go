// Package auth implements single-owner passkey login and cookie sessions.
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/drTragger/mykola-miniapp/internal/store"
)

const (
	// The __Host- prefix stops sibling subdomains from planting this cookie.
	CookieName   = "__Host-mykola_session"
	SessionTTL   = 30 * 24 * time.Hour
	SetupCodeTTL = 15 * time.Minute

	flowTTL  = 5 * time.Minute
	maxFlows = 1000
)

var (
	ErrBadCode = errors.New("invalid or expired setup code")
	ErrFlow    = errors.New("login attempt expired, try again")
)

type Service struct {
	db     *sql.DB
	wa     *webauthn.WebAuthn
	origin string
	userID []byte

	mu    sync.Mutex
	flows map[string]flow
}

type flow struct {
	session  webauthn.SessionData
	codeHash string // set for registration only
	expires  time.Time
}

type owner struct {
	id    []byte
	creds []webauthn.Credential
}

func (o owner) WebAuthnID() []byte                         { return o.id }
func (o owner) WebAuthnName() string                       { return "mykola" }
func (o owner) WebAuthnDisplayName() string                { return "Mykola Hub" }
func (o owner) WebAuthnCredentials() []webauthn.Credential { return o.creds }

// New builds the service for one public origin, e.g. https://app.example.com.
func New(db *sql.DB, origin string) (*Service, error) {
	u, err := url.Parse(origin)
	if err != nil || u.Hostname() == "" {
		return nil, fmt.Errorf("invalid auth origin %q", origin)
	}

	wa, err := webauthn.New(&webauthn.Config{
		RPID:          u.Hostname(),
		RPDisplayName: "Mykola Hub",
		RPOrigins:     []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired,
			UserVerification: protocol.VerificationRequired,
		},
	})
	if err != nil {
		return nil, err
	}

	encoded, err := store.GetKV(db, "user_handle")
	if err != nil {
		return nil, err
	}
	if encoded == "" {
		encoded = randomToken()
		if err := store.SetKV(db, "user_handle", encoded); err != nil {
			return nil, err
		}
	}
	userID, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}

	return &Service{db: db, wa: wa, origin: origin, userID: userID, flows: map[string]flow{}}, nil
}

// NewSetupCode replaces any previous code. Only its hash is stored.
func NewSetupCode(db *sql.DB) (string, error) {
	raw := make([]byte, 10)
	_, _ = rand.Read(raw)
	code := base32.StdEncoding.EncodeToString(raw)

	_, err := db.Exec(`INSERT INTO setup_code (id, code_hash, expires_at) VALUES (1, ?, ?)
		ON CONFLICT(id) DO UPDATE SET code_hash = excluded.code_hash, expires_at = excluded.expires_at`,
		hash(code), time.Now().Add(SetupCodeTTL).Unix())
	if err != nil {
		return "", err
	}
	return code[:4] + "-" + code[4:8] + "-" + code[8:12] + "-" + code[12:], nil
}

// HookToken returns the token local apps use to send notifications, creating it once.
func HookToken(db *sql.DB) (string, error) {
	token, err := store.GetKV(db, "hook_token")
	if err != nil || token != "" {
		return token, err
	}
	token = randomToken()
	return token, store.SetKV(db, "hook_token", token)
}

func (s *Service) BeginRegistration(code string) (*protocol.CredentialCreation, error) {
	codeHash := hash(normalizeCode(code))

	var stored string
	err := s.db.QueryRow(`SELECT code_hash FROM setup_code WHERE expires_at > ?`, time.Now().Unix()).Scan(&stored)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrBadCode
	}
	if err != nil {
		return nil, err
	}
	if subtle.ConstantTimeCompare([]byte(stored), []byte(codeHash)) != 1 {
		return nil, ErrBadCode
	}

	user, err := s.owner()
	if err != nil {
		return nil, err
	}
	options, session, err := s.wa.BeginRegistration(user,
		webauthn.WithExclusions(webauthn.Credentials(user.creds).CredentialDescriptors()))
	if err != nil {
		return nil, err
	}
	s.putFlow(flow{session: *session, codeHash: codeHash})
	return options, nil
}

// FinishRegistration stores the passkey, burns the setup code and returns a session token.
func (s *Service) FinishRegistration(body []byte, deviceName string) (string, error) {
	parsed, err := protocol.ParseCredentialCreationResponseBytes(body)
	if err != nil {
		return "", err
	}
	f, ok := s.takeFlow(parsed.Response.CollectedClientData.Challenge)
	if !ok || f.codeHash == "" {
		return "", ErrFlow
	}
	user, err := s.owner()
	if err != nil {
		return "", err
	}
	cred, err := s.wa.CreateCredential(user, f.session, parsed)
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(cred)
	if err != nil {
		return "", err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	res, err := tx.Exec(`DELETE FROM setup_code WHERE code_hash = ? AND expires_at > ?`, f.codeHash, time.Now().Unix())
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n != 1 {
		return "", ErrBadCode
	}
	if _, err := tx.Exec(`INSERT INTO credentials (id, data, created_at, name) VALUES (?, ?, ?, ?)`,
		credID(cred), string(data), time.Now().Unix(), deviceName); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", err
	}
	return s.newSession(credID(cred))
}

func (s *Service) BeginLogin() (*protocol.CredentialAssertion, error) {
	options, session, err := s.wa.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, err
	}
	s.putFlow(flow{session: *session})
	return options, nil
}

func (s *Service) FinishLogin(body []byte) (string, error) {
	parsed, err := protocol.ParseCredentialRequestResponseBytes(body)
	if err != nil {
		return "", err
	}
	f, ok := s.takeFlow(parsed.Response.CollectedClientData.Challenge)
	if !ok || f.codeHash != "" {
		return "", ErrFlow
	}

	cred, err := s.wa.ValidateDiscoverableLogin(func(_, handle []byte) (webauthn.User, error) {
		if subtle.ConstantTimeCompare(handle, s.userID) != 1 {
			return nil, errors.New("unknown user")
		}
		return s.owner()
	}, f.session, parsed)
	if err != nil {
		return "", err
	}
	if cred.Authenticator.CloneWarning {
		return "", errors.New("passkey signature counter went backwards")
	}

	data, err := json.Marshal(cred)
	if err != nil {
		return "", err
	}
	if _, err := s.db.Exec(`UPDATE credentials SET data = ? WHERE id = ?`, string(data), credID(cred)); err != nil {
		return "", err
	}
	return s.newSession(credID(cred))
}

// Session reports whether the request carries a live session and when the
// owner last confirmed it with a passkey.
func (s *Service) Session(r *http.Request) (verifiedAt time.Time, ok bool) {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return time.Time{}, false
	}
	var ts int64
	if err := s.db.QueryRow(`SELECT verified_at FROM sessions WHERE token_hash = ? AND expires_at > ?`,
		hash(c.Value), time.Now().Unix()).Scan(&ts); err != nil {
		return time.Time{}, false
	}
	return time.Unix(ts, 0), true
}

// SameOrigin blocks cross-site writes. SameSite cookies alone are not enough:
// other apps on sibling subdomains count as the same site.
func (s *Service) SameOrigin(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return true
	}
	return r.Header.Get("Origin") == s.origin
}

func (s *Service) Logout(r *http.Request) error {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return nil //nolint:nilerr // no cookie means nothing to log out
	}
	_, err = s.db.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hash(c.Value))
	return err
}

func Cookie(token string) *http.Cookie {
	c := &http.Cookie{
		Name: CookieName, Value: token, Path: "/", MaxAge: int(SessionTTL.Seconds()),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	}
	if token == "" {
		c.MaxAge = -1
	}
	return c
}

func (s *Service) newSession(credentialID string) (string, error) {
	token, now := randomToken(), time.Now()
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, now.Unix()); err != nil {
		return "", err
	}
	if _, err := s.db.Exec(`UPDATE credentials SET last_used_at = ? WHERE id = ?`, now.Unix(), credentialID); err != nil {
		return "", err
	}
	_, err := s.db.Exec(`INSERT INTO sessions (token_hash, verified_at, expires_at, credential_id) VALUES (?, ?, ?, ?)`,
		hash(token), now.Unix(), now.Add(SessionTTL).Unix(), credentialID)
	return token, err
}

func (s *Service) owner() (owner, error) {
	o := owner{id: s.userID}
	rows, err := s.db.Query(`SELECT data FROM credentials`)
	if err != nil {
		return o, err
	}
	defer rows.Close()
	for rows.Next() {
		var data string
		var cred webauthn.Credential
		if err := rows.Scan(&data); err != nil {
			return o, err
		}
		if err := json.Unmarshal([]byte(data), &cred); err != nil {
			return o, err
		}
		o.creds = append(o.creds, cred)
	}
	return o, rows.Err()
}

func (s *Service) putFlow(f flow) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	var oldestKey string
	var oldest time.Time
	for k, v := range s.flows {
		if now.After(v.expires) {
			delete(s.flows, k)
		} else if oldestKey == "" || v.expires.Before(oldest) {
			oldestKey, oldest = k, v.expires
		}
	}
	if len(s.flows) >= maxFlows {
		delete(s.flows, oldestKey)
	}
	f.expires = now.Add(flowTTL)
	s.flows[f.session.Challenge] = f
}

// takeFlow is single use, so a challenge can never be replayed.
func (s *Service) takeFlow(challenge string) (flow, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.flows[challenge]
	delete(s.flows, challenge)
	return f, ok && time.Now().Before(f.expires)
}

func credID(c *webauthn.Credential) string { return base64.RawURLEncoding.EncodeToString(c.ID) }

func hash(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

func randomToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func normalizeCode(code string) string {
	return strings.ToUpper(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(code)))
}
