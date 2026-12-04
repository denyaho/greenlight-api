package main

import (
	"errors"
	"net/http"
	"strconv"
	"encoding/json/v2"
	"encoding/json/jsontext"

	"github.com/greenlight-api/internal/models"
	"github.com/julienschmidt/httprouter"
)
func (app *application) readIDParam(r *http.Request) (int, error) {
	params := httprouter.ParamsFromContext(r.Context())

	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil {
		return 0, err
	}

	if !(id > 0) {
		return 0, errors.New("invalid id parameter")
	}
	return id, nil
}

type envelope map[string]any

func (app *application) writeJSON(w http.ResponseWriter, status int, data envelope, headers http.Header) error {

	opts := []json.Options{
		json.Deterministic(true),
		jsontext.Multiline(true),
		json.WithMarshalers(models.RuntimeMarshaler),
	}

	js, err := json.Marshal(data, opts...)
	if err != nil {
		return err
	}

	js = append(js, '\n')

	for key, values := range headers {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(js)
	return nil
}

func (app *application) readJSON(w http.ResponseWriter, r *http.Request, dst any) error {

	if err := json.UnmarshalRead(r.Body, dst); err != nil {
		var synErr *jsontext.SyntacticError
		var semErr *json.SemanticError

		switch {
		case errors.As(err, &synErr):
			return &badRequestError{
				Message: "there was a syntactic error",
			}
		case errors.As(err, &semErr):
			return &badRequestError{
				Message: "there was a semantic error",
			}
		default:
			return err
		}
	}
	return nil
}