package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/greenlight-api/internal/models"
	"github.com/greenlight-api/internal/validator"
)

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title string `json:"title"`
		Year int `json:"year"`
		Genres []string `json:"genres"`	
		Runtime models.Runtime `json:"runtime"`
	}

	err := app.readJSON(w, r, &input)
	if err != nil {
		var badRequestErr *badRequestError
		switch {
			case errors.As(err, &badRequestErr):
				app.badRequestResponse(w, r, err)
			default:
				app.serverErrorResponse(w, r, err)
		}
		return
	}
	v := validator.New()
	v.Check(input.Title != "", "title", "must be provided")
	v.Check(len(input.Title) <= 500, "title", "must not be more than 500 bytes long")
	
	v.Check(input.Year != 0, "year", "must be provided")
	v.Check(input.Year >= 1888, "year", "must be greater than or equal to 1888")
	v.Check(input.Year <= time.Now().Year(), "year", "must not be in the future")

	v.Check(input.Runtime != 0, "runtime", "must be provided")
	v.Check(input.Runtime > 0, "runtime", "must be a positive integer")

	v.Check(input.Genres != nil, "genres", "must be provided")
	v.Check(len(input.Genres) >= 1, "genres", "must contain at least 1 genre")
	v.Check(len(input.Genres) <= 5, "genres", "must not contain more than 5 genres")

	v.Check(validator.Unique(input.Genres), "genres", "must not contain duplicate values")

	if !v.Valid() {
		app.failedValidationResponse(w, r, v.Errors)
		return
	}

	fmt.Fprintf(w, "%+v\n", input)
}

func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {

	id, err := app.readIDParam(r)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	movie := models.Movie{
		ID: id,
		CreatedAt: time.Now(),
		Title: "Casablanca",
		Year: 1942,
		Runtime: models.Runtime(time.Hour + 42*time.Minute),
		Genres: []string{"drama", "romance", "war"},
		Version: 1,
	}
	if err := app.writeJSON(w, http.StatusOK, envelope{"movie": movie}, nil); err != nil {
		app.serverErrorResponse(w, r, err)
	}
}