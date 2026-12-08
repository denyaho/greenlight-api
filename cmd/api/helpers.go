package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"fmt"
	"slices"
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"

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

	r.Body = http.MaxBytesReader(w, r.Body, 1_048_576)

	opts := []json.Options{
		json.RejectUnknownMembers(true),
		json.WithUnmarshalers(models.RuntimeUnMarshaler),
	}

	if err := json.UnmarshalRead(r.Body, dst, opts...); err != nil {
		var synErr *jsontext.SyntacticError
		var semErr *json.SemanticError
		var maxByteErr *http.MaxBytesError

		switch {
		case errors.As(err, &maxByteErr):
			return convertMaxBytesErrorToBadRequest(maxByteErr)
		case errors.As(err, &synErr):
			return convertSyntacticErrorToBadRequest(synErr)
		case errors.As(err, &semErr):
			if isClientSideSemanticError(semErr) {
				return convertSemanticErrorToBadRequest(semErr)
			}
		default:
			return err
		}
	}
	return nil
}

func convertMaxBytesErrorToBadRequest(maxByteErr *http.MaxBytesError) *badRequestError {
	return &badRequestError{
		Message: fmt.Sprintf("request body must not be larger than %d bytes", maxByteErr.Limit),
	}
}
func convertSyntacticErrorToBadRequest(synErr *jsontext.SyntacticError) *badRequestError {
	if errors.Is(synErr, io.ErrUnexpectedEOF) && synErr.ByteOffset == 0 {
		return &badRequestError{
			Message: "request body must not be empty",
		}
	}
	var buf strings.Builder
	pointer := string(synErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}

	fmt.Fprintf(&buf, "%s containes malformed JSON", pointer)
	offset := synErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}

	errDetail := synErr.Err.Error()
	if errDetail == "unexpected EOF" {
		errDetail = "unexpected end of JSON"
	}

	fmt.Fprintf(&buf, ": %s", errDetail)
	return &badRequestError{
		Message: buf.String(),
	}
}

func isClientSideSemanticError(semErr *json.SemanticError) bool {

	if semErr.Err != nil {
		msgs := []string{
			"ambiguous object member name",
			"cannot derive concrete type for nil interface with finite type set",
			"Go struct has no exported fields",
			"value must be passed as a non-nil pointer reference",
		}
		if slices.Contains(msgs, semErr.Err.Error()) {
			return false
		}
	}
	if semErr.ByteOffset == 0 && semErr.JSONKind != jsontext.KindBeginObject {
		return true
	}

	if semErr.ByteOffset > 0 {
		return true
	}

	return false
}

func convertSemanticErrorToBadRequest(semErr *json.SemanticError) *badRequestError {
	if errors.Is(semErr, json.ErrUnknownName) {
		return &badRequestError{
			Message: fmt.Sprintf("request body contains unknown key %s", semErr.JSONPointer),
		}
	}

	var buf strings.Builder

	pointer := string(semErr.JSONPointer)
	if pointer == "" {
		pointer = "request body"
	}

	fmt.Fprintf(&buf, "%s contains an unsupported JSON type or invalid value", pointer)

	offset := semErr.ByteOffset
	if offset > 0 {
		fmt.Fprintf(&buf, " at position %d", offset)
	}
	return &badRequestError{
		Message: buf.String(),
	}
}

func openDB(cfg config) (*sql.DB, error) {

	db, err := sql.Open("postgres", cfg.db.dsn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db.SetConnMaxIdleTime(cfg.db.maxIdleTime)
	db.SetMaxOpenConns(cfg.db.maxOpenConns)
	db.SetMaxIdleConns(cfg.db.maxIdleConns)

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
