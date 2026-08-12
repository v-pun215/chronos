package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

const bureauCookieName = "tpb_session"

var bureauPassword string
var bureauSessionKey []byte

func loadConfig(path string) error {
	if data, err := os.ReadFile(path); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if ok {
				clean := strings.TrimSpace(value)
				clean = strings.Trim(clean, "\"")
				clean = strings.TrimRight(clean, "\r")
				os.Setenv(strings.TrimSpace(key), clean)
			}
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	bureauPassword = os.Getenv("PASSWORD")
	secret := os.Getenv("SESSION_SECRET")
	bureauSessionKey = []byte(secret)
	return nil
}

func validBureauPassword(password string) bool {
	return subtle.ConstantTimeCompare([]byte(password), []byte(bureauPassword)) == 1
}

func setBureauSession(w http.ResponseWriter) {
	expires := time.Now().Add(8 * time.Hour).Unix()
	payload := "tpb:" + strconv.FormatInt(expires, 10)
	signature := signSession(payload)
	http.SetCookie(w, &http.Cookie{Name: bureauCookieName, Value: base64.RawURLEncoding.EncodeToString([]byte(payload + "." + signature)), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, Secure: false, Expires: time.Unix(expires, 0), MaxAge: 8 * 60 * 60})
}

func clearBureauSession(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: bureauCookieName, Value: "", Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
}

func isBureauAuthenticated(r *http.Request) bool {
	cookie, err := r.Cookie(bureauCookieName)
	if err != nil {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(cookie.Value)
	if err != nil {
		return false
	}
	parts := strings.Split(string(raw), ".")
	if len(parts) != 2 || !hmac.Equal([]byte(parts[1]), []byte(signSession(parts[0]))) {
		return false
	}
	expires, err := strconv.ParseInt(strings.TrimPrefix(parts[0], "tpb:"), 10, 64)
	return err == nil && time.Now().Unix() < expires
}

func signSession(payload string) string {
	mac := hmac.New(sha256.New, bureauSessionKey)
	mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func requireBureauAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !isBureauAuthenticated(r) {
			writeAPIError(w, http.StatusUnauthorized, "bureau authentication required")
			return
		}
		next(w, r)
	}
}
