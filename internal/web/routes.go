package web

import "net/http"

func (app *app) Routes() http.Handler {
	router := http.NewServeMux()

	return router
}