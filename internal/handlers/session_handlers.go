package handlers

import (
	"net/http"

	"github.com/lakshsetia/session-authentication/internal/db"
	"github.com/lakshsetia/session-authentication/internal/utils"
	"github.com/lakshsetia/session-authentication/internal/web"
)

func AuthenticateUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")	
		user, err := web.AuthenticateSession(r, db)
		if err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageUnauthorized), http.StatusUnauthorized)
			return
		}
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageAuthenticationSuccessfull), http.StatusOK)
	})
}

func LogoutUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		user, err := web.AuthenticateSession(r, db)
		if err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageUnauthorized), http.StatusUnauthorized)
			return
		}
		if err = web.DeleteSession(r, db); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelDatabase, err.Error()), http.StatusInternalServerError)
			return
		}	
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageLogoutSuccessfull), http.StatusOK)
	})
}