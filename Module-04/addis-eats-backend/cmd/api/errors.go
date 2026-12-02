package main

import (
	"errors"
	"net/http"

	"example.com/m/internal/menu"
	"example.com/m/internal/order"
	"example.com/m/internal/validator"
)

func (app *application) badRequest(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusBadRequest, envelope{
		"error": message,
	})
}
func (app *application) serverError(w http.ResponseWriter, err error) {
	writeJSON(w, http.StatusInternalServerError, envelope{
		"error":   "the server encountered a problem",
		"message": err,
	})
}
func (app *application) notFound(w http.ResponseWriter, msg string) {
	writeJSON(w, http.StatusNotFound, envelope{
		"error": msg,
	})
}

func (app *application) failedValidation(w http.ResponseWriter, fields map[string]string) {
	writeJSON(w, http.StatusUnprocessableEntity,
		envelope{"error": map[string]any{
			"message": "the request was not valid",
			"fields":  fields,
		}})
}

func (app *application) handleError(w http.ResponseWriter, err error) {
	var vErr *validator.Error
	switch {
	case errors.As(err, &vErr):
		app.failedValidation(w, vErr.Fields)
	case errors.Is(err, menu.ErrNotFound),
		errors.Is(err, order.ErrNotFound):
		app.notFound(w, "resource not found")
	case errors.Is(err, order.ErrIllegalTransition):
		// app.conflict(w, "that transition is not allowed")
	default:
		app.serverError(w, err)
	}
}
