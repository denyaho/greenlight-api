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

	movie := models.Movie{
		Title: input.Title,
		Year: input.Year,
		Runtime: input.Runtime,
		Genres: input.Genres,
	}
	v := validator.New()

	models.ValidateMovie(v, movie)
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