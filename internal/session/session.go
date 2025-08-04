package session

import (
	"net/http"
	"time"

	"github.com/lakshsetia/session-authentication/internal/db"
	"github.com/lakshsetia/session-authentication/internal/models"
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

func AuthenticateSession(r *http.Request, db db.DB) (models.User, error) {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return models.User{}, err
	}
	sessionToken, csrfToken := cookie.Value, r.Header.Get("X-CSRF-Token")
	user, err := db.AuthenticateSession(sessionToken, csrfToken)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func DeleteSession(r *http.Request, db db.DB) error {
	cookie, err := r.Cookie("session_token")
	if err != nil {
		return err
	}
	if err = db.DeleteSession(cookie.Value); err != nil {
		return err
	}
	return nil
}

func CleanupExpiredSessions(db db.DB, stopCh <-chan struct{}) {
	ticker := time.Tick(10 * time.Minute)
	go func() {
		for {
			select {
			case <-ticker:
				db.CleanupExpiredSessions()
			case <-stopCh:
				return
			}
		}
	}()
}

func ClearSessionCookies(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name: "session_token",
		Value: "",
		Expires: time.Now().Add(-time.Hour),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Path: "/",
	})
	http.SetCookie(w, &http.Cookie{
		Name: "csrf_token",
		Value: "",
		Expires: time.Now().Add(-time.Hour),
		HttpOnly: false,
		SameSite: http.SameSiteLaxMode,
		Path: "/",
	})
}