package main

import "net/http"

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()
	
    mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
        http.ServeFile(w, r, "./index.html")
    })
    mux.HandleFunc("GET /v1/healthcheck", app.healthcheckHandler)
	mux.HandleFunc("POST /v1/feedback", app.createFeedbackHandler)
	mux.HandleFunc("GET /v1/feedback", app.showAllFeedbackHandler)
	mux.HandleFunc("GET /v1/feedback/names", app.listNamesHandler)
	mux.HandleFunc("GET /v1/feedback/emails", app.listEmailsHandler)
	mux.HandleFunc("GET /v1/feedback/subjects", app.listSubjectsHandler)
	mux.HandleFunc("GET /v1/feedback/messages", app.listMessagesHandler)
	mux.HandleFunc("DELETE /v1/feedback/{id}", app.deleteFeedbackHandler)
	mux.HandleFunc("PATCH /v1/feedback/{id}", app.updateFeedbackHandler)

	return mux
}