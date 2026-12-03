package main

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/julienschmidt/httprouter"
)

func (app *application) createMovieHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("ok"))
}

func (app *application) showMovieHandler(w http.ResponseWriter, r *http.Request) {

	params := httprouter.ParamsFromContext(r.Context())
	id, err := strconv.Atoi(params.ByName("id"))
	if err != nil{
		http.NotFound(w, r)
		return
	}
	if !(id > 0){
		http.NotFound(w, r)
		return
	}
	fmt.Fprintf(w, "show the details of movie %d", id)
}