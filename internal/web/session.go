package web

import (
	"net/http"

	"github.com/lakshsetia/session-authentication/internal/db"
)

func CreateUserSession(w http.ResponseWriter, userId string,  db db.DB) error {
	sessionToken, csrfToken, expiresAt, err := db.CreateSession(userId)
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name: "session_token",
		Value: sessionToken,
		Expires: expiresAt,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	http.SetCookie(w, &http.Cookie{
		Name: "csrf_token",
		Value: csrfToken,
		Expires: expiresAt,
		HttpOnly: false,
	})
	return nil
}