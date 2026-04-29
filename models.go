package main

import (
	
)

type Feedback struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Email   string `json:"email"`
	Subject string `json:"subject"`
	Message string `json:"message"`
}

func (app *application) insertFeedback(f *Feedback) error {
	query := `INSERT INTO feedback (name, email, subject, message) 
              VALUES ($1, $2, $3, $4) RETURNING id`
	return app.db.QueryRow(query, f.Name, f.Email, f.Subject, f.Message).Scan(&f.ID)
}

func (app *application) getAllFeedback() ([]*Feedback, error) {
	query := `SELECT id, name, email, subject, message FROM feedback`
	rows, err := app.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var feedbacks []*Feedback
	for rows.Next() {
		var f Feedback
		rows.Scan(&f.ID, &f.Name, &f.Email, &f.Subject, &f.Message)
		feedbacks = append(feedbacks, &f)
	}
	return feedbacks, nil
}

func (app *application) deleteFeedback(id int64) error {
	query := `DELETE FROM feedback WHERE id = $1`
	_, err := app.db.Exec(query, id)
	return err
}

func (app *application) updateFeedback(f *Feedback) error {
	query := `UPDATE feedback SET name=$1, email=$2, subject=$3, message=$4 WHERE id=$5`
	_, err := app.db.Exec(query, f.Name, f.Email, f.Subject, f.Message, f.ID)
	return err
}

func (app *application) getColumn(col string) ([]string, error) {
	query := "SELECT " + col + " FROM feedback"
	rows, err := app.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []string
	for rows.Next() {
		var s string
		rows.Scan(&s)
		results = append(results, s)
	}
	return results, nil
}