package main

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

func TestPageNotFound(t *testing.T) {
	router := httprouter.New()
	router.NotFound = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// w.WriteHeader(http.StatusNotFound)
		// w.Write([]byte("Page not found 404"))
		fmt.Fprint(w, "Page not found 404")
	})
	request := httptest.NewRequest("GET", "http://localhost:8080/notfound", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	bytes, _ := io.ReadAll(recorder.Body)
	assert.Equal(t, "Page not found 404", string(bytes))
}
