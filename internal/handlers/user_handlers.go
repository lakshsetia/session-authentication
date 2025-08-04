package handlers

import (
	"net/http"

	"github.com/lakshsetia/session-authentication/internal/db"
	"github.com/lakshsetia/session-authentication/internal/models"
	"github.com/lakshsetia/session-authentication/internal/session"
	"github.com/lakshsetia/session-authentication/internal/utils"
)

func RegisterUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageInvalidMethod), http.StatusMethodNotAllowed)
			return
		}
		var user models.User
		if err := utils.ReadJSON(r, &user); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, err.Error()), http.StatusBadRequest)
			return
		}
		if err := user.Validate(); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, err.Error()), http.StatusBadRequest)
			return
		}	
		var err error
		user.Password, err = utils.GeneratePasswordHash(user.Password)
		if err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageRegistrationFailed), http.StatusBadRequest)
			return
		}
		user.ID, err = db.CreateUser(&user)
		if err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelDatabase, err.Error()), http.StatusInternalServerError)
			return
		}
		if err = session.CreateUserSession(w, user.ID, db); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelDatabase, err.Error()), http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageRegistrationSuccessfull), http.StatusOK)
	})
}

func LoginUser(db db.DB) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, utils.MessageInvalidMethod), http.StatusMethodNotAllowed)
			return
		}
		var loginUser models.Login
		if err := utils.ReadJSON(r, &loginUser); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, err.Error()), http.StatusBadRequest)
			return
		}
		if err := loginUser.Validate(); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, err.Error()), http.StatusBadRequest)
			return
		}	
		user, err := db.AuthenticateUser(&loginUser)
		if err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelBackend, err.Error()), http.StatusBadRequest)
			return
		}
		if err = session.CreateUserSession(w, user.ID, db); err != nil {
			utils.WriteJSON(w, utils.NewErrorResponse(utils.LevelDatabase, err.Error()), http.StatusInternalServerError)
			return
		}
		utils.WriteJSON(w, utils.NewUserResponse(user.Name, user.Email, utils.MessageLoginSuccessfull), http.StatusOK)
	})
}