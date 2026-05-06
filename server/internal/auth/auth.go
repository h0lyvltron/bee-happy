package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

const cookieName = "bee_admin"

// AdminPIN returns BEE_ADMIN_PIN; empty means admin routes are open (LAN dev only).
func AdminPIN() string {
	return strings.TrimSpace(os.Getenv("BEE_ADMIN_PIN"))
}

func sessionSecret() string {
	if s := os.Getenv("BEE_SESSION_SECRET"); s != "" {
		return s
	}
	return "dev-insecure-change-BEE_SESSION_SECRET"
}

func sign(msg string) string {
	mac := hmac.New(sha256.New, []byte(sessionSecret()))
	mac.Write([]byte(msg))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// SetAdminCookie sets signed cookie after successful PIN.
func SetAdminCookie(w http.ResponseWriter) {
	payload := fmt.Sprintf("ok:%d", time.Now().Unix())
	sig := sign(payload)
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    base64.RawURLEncoding.EncodeToString([]byte(payload+"|"+sig)),
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400,
	})
}

func ClearAdminCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1})
}

func ValidAdmin(r *http.Request) bool {
	if AdminPIN() == "" {
		return true
	}
	c, err := r.Cookie(cookieName)
	if err != nil || c.Value == "" {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return false
	}
	parts := strings.SplitN(string(raw), "|", 2)
	if len(parts) != 2 {
		return false
	}
	if sign(parts[0]) != parts[1] {
		return false
	}
	// payload "ok:RFC3339Nano" — optional: check age
	return strings.HasPrefix(parts[0], "ok:")
}
