package web

import (
	"net/http"

	"github.com/lakshsetia/session-authentication/internal/handlers"
)

func (app *app) Routes() http.Handler {
	router := http.NewServeMux()
	router.Handle("/user/register", handlers.RegisterUser(app.db))	
	router.Handle("/user/login", handlers.LoginUser(app.db))
	router.Handle("/user/auth", handlers.AuthenticateUser(app.db))
	router.Handle("/user/logout", handlers.LogoutUser(app.db))
	return router
}