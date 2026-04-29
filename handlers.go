package main

import (
	"net/http"
	"strconv"
)

func (app *application) createFeedbackHandler(w http.ResponseWriter, r *http.Request) {
	var input Feedback
	if err := app.readJSON(w, r, &input); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	app.insertFeedback(&input)
	app.writeJSON(w, http.StatusCreated, envelope{"feedback": input}, nil)
}

func (app *application) showAllFeedbackHandler(w http.ResponseWriter, r *http.Request) {
	feedbacks, _ := app.getAllFeedback()
	app.writeJSON(w, http.StatusOK, envelope{"feedback": feedbacks}, nil)
}

func (app *application) deleteFeedbackHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	app.deleteFeedback(id)
	app.writeJSON(w, http.StatusOK, envelope{"message": "deleted"}, nil)
}

func (app *application) updateFeedbackHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	var input Feedback
	app.readJSON(w, r, &input)
	input.ID = id
	app.updateFeedback(&input)
	app.writeJSON(w, http.StatusOK, envelope{"feedback": input}, nil)
}

// Specific column handlers
func (app *application) listNamesHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.getColumn("name")
	app.writeJSON(w, http.StatusOK, envelope{"names": data}, nil)
}

func (app *application) listEmailsHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.getColumn("email")
	app.writeJSON(w, http.StatusOK, envelope{"emails": data}, nil)
}

func (app *application) listSubjectsHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.getColumn("subject")
	app.writeJSON(w, http.StatusOK, envelope{"subjects": data}, nil)
}

func (app *application) listMessagesHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := app.getColumn("message")
	app.writeJSON(w, http.StatusOK, envelope{"messages": data}, nil)
}

func (app *application) healthcheckHandler(w http.ResponseWriter, r *http.Request) {
	data := envelope{
		"status":      "available",
		"environment": "development",
		"version":     "1.0.0",
	}

	err := app.writeJSON(w, http.StatusOK, data, nil)
	if err != nil {
		http.Error(w, "The server encountered a problem", http.StatusInternalServerError)
	}
}