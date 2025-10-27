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

type LogMiddleware struct {
	http.Handler
}

func (middleware *LogMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	fmt.Println("Receive requst")
	middleware.Handler.ServeHTTP(w, r)
}

func TestMiddleware(t *testing.T) {
	router := httprouter.New()
	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Middleware Test")
	})
	middleware := LogMiddleware{router}
	request := httptest.NewRequest("GET", "http://localhost:8080/", nil)
	rescord := httptest.NewRecorder()
	middleware.ServeHTTP(rescord, request)
	response := rescord.Result()
	body, _ := io.ReadAll(response.Body)
	// if string(body) != "Receive requestMiddleware Test" {
	// 	t.Errorf("Expected 'Receive requestMiddleware Test', got '%s'", body)
	// }
	assert.Equal(t, "Middleware Test", string(body))
}
