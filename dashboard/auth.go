package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	sessionCookieName = "nexsec_session"
	sessionTTL        = 12 * time.Hour
	maxLoginFailures  = 5
	loginLockout      = 5 * time.Minute
	pbkdf2Iterations  = 210_000
)

type loginFailure struct {
	count       int
	lockedUntil time.Time
}

type authManager struct {
	mu           sync.Mutex
	username     string
	salt         []byte
	passwordHash []byte
	sessions     map[string]time.Time
	failures     map[string]*loginFailure
}

func newAuthManager(username, password string) *authManager {
	salt := make([]byte, 16)
	_, _ = rand.Read(salt)
	hash, _ := pbkdf2.Key(sha256.New, password, salt, pbkdf2Iterations, 32)
	return &authManager{
		username:     username,
		salt:         salt,
		passwordHash: hash,
		sessions:     map[string]time.Time{},
		failures:     map[string]*loginFailure{},
	}
}

func (a *authManager) checkPassword(password string) bool {
	hash, err := pbkdf2.Key(sha256.New, password, a.salt, pbkdf2Iterations, len(a.passwordHash))
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(hash, a.passwordHash) == 1
}

func (a *authManager) lockRemaining(ip string) time.Duration {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.failures[ip]
	if f == nil {
		return 0
	}
	if f.lockedUntil.IsZero() {
		return 0
	}
	if wait := time.Until(f.lockedUntil); wait > 0 {
		return wait
	}
	delete(a.failures, ip)
	return 0
}

func (a *authManager) recordFailure(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	f := a.failures[ip]
	if f == nil {
		f = &loginFailure{}
		a.failures[ip] = f
	}
	f.count++
	if f.count >= maxLoginFailures {
		f.lockedUntil = time.Now().Add(loginLockout)
		f.count = 0
	}
}

func (a *authManager) clearFailures(ip string) {
	a.mu.Lock()
	delete(a.failures, ip)
	a.mu.Unlock()
}

func (a *authManager) newSession() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	a.mu.Lock()
	now := time.Now()
	for t, exp := range a.sessions {
		if now.After(exp) {
			delete(a.sessions, t)
		}
	}
	a.sessions[token] = now.Add(sessionTTL)
	a.mu.Unlock()
	return token, nil
}

func (a *authManager) validSession(token string) bool {
	if token == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.sessions[token]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(a.sessions, token)
		return false
	}
	return true
}

func (a *authManager) deleteSession(token string) {
	a.mu.Lock()
	delete(a.sessions, token)
	a.mu.Unlock()
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func requestIsHTTPS(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func (s *server) authenticated(r *http.Request) bool {
	c, err := r.Cookie(sessionCookieName)
	if err != nil {
		return false
	}
	return s.auth.validSession(c.Value)
}

func (s *server) setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsHTTPS(r),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   int(sessionTTL.Seconds()),
	})
}

func (s *server) clearSessionCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   requestIsHTTPS(r),
		SameSite: http.SameSiteStrictMode,
		MaxAge:   -1,
	})
}

func (s *server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	ip := clientIP(r)
	if wait := s.auth.lockRemaining(ip); wait > 0 {
		w.Header().Set("Retry-After", strconv.Itoa(int(wait.Seconds())+1))
		writeError(w, http.StatusTooManyRequests, "muitas tentativas; tente novamente em instantes")
		return
	}
	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeBody(w, r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if subtle.ConstantTimeCompare([]byte(payload.Username), []byte(s.auth.username)) != 1 || !s.auth.checkPassword(payload.Password) {
		s.auth.recordFailure(ip)
		writeError(w, http.StatusUnauthorized, "usuário ou senha inválidos")
		return
	}
	s.auth.clearFailures(ip)
	token, err := s.auth.newSession()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erro ao criar sessão")
		return
	}
	s.setSessionCookie(w, r, token)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	if c, err := r.Cookie(sessionCookieName); err == nil {
		s.auth.deleteSession(c.Value)
	}
	s.clearSessionCookie(w, r)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *server) handleSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"authenticated": s.authenticated(r)})
}
