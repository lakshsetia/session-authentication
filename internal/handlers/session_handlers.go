package handlers

import (
	"net/http"

	"github.com/lakshsetia/session-authentication/internal/db"
	"github.com/lakshsetia/session-authentication/internal/session"
	"github.com/lakshsetia/session-authentication/internal/utils"
)

func AuthenticateUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")	
		user, err := session.AuthenticateSession(r, db)
		if err != nil {
			session.ClearSessionCookies(w)
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageUnauthorized), http.StatusUnauthorized)
			return
		}
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageAuthenticationSuccessfull), http.StatusOK)
	})
}

func LogoutUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		user, err := session.AuthenticateSession(r, db)
		if err != nil {
			session.ClearSessionCookies(w)
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageUnauthorized), http.StatusUnauthorized)
			return
		}
		if err = session.DeleteSession(r, db); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelDatabase, err.Error()), http.StatusInternalServerError)
			return
		}	
		session.ClearSessionCookies(w)
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageLogoutSuccessfull), http.StatusOK)
	})
}