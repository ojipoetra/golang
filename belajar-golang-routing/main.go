package main

import (
	"fmt"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func main() {
	router := httprouter.New()
	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Hello Wordl!...")
	})
	router.GET("/products/:id", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Product " + p.ByName("id")
		fmt.Fprint(w, text)
	})
	router.GET("/products/:id/items/:itemId", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Product " + p.ByName("id") + " item " + p.ByName("itemId")
		fmt.Fprint(w, text)
	})
	router.GET("/images/*image", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Image : " + p.ByName("image")
		fmt.Fprint(w, text)
	})

	// router.PanicHandler = func(w http.ResponseWriter, r *http.Request, err interface{}) {
	// 	http.Error(w, fmt.Sprintf("Panic occurred: %v", err), http.StatusInternalServerError)
	// }

	router.GET("/notfound", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		http.NotFound(w, r) //
	})

	server := http.Server{
		Handler: router,
		Addr:    "localhost:8080",
	}
	server.ListenAndServe()
}
