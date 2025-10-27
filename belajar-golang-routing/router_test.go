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

func TestRouter(t *testing.T) {
	router := httprouter.New() // membuat router baru
	router.GET("/", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Hello World!")
	}) //Menambahkan handler untuk route GET /. Handler ini hanya menulis "Hello World!" ke body response.

	request := httptest.NewRequest("GET", "http://localhost:8080/", nil) // Membuat request HTTP GET ke route "/". Ini adalah request yang akan kita uji.
	recorder := httptest.NewRecorder()                                   // Membuat ResponseRecorder, yaitu object untuk menangkap semua output dari handler: status code, header, dan body response.

	router.ServeHTTP(recorder, request)           // Menjalankan handler yang telah kita buat dengan request dan recorder. Ini akan mengeksekusi handler untuk route "/" dan menyimpan hasilnya di recorder.
	response := recorder.Result()                 // Mengambil hasil response dari recorder. Ini adalah object http.Response yang berisi status code, header, dan body response.
	body, _ := io.ReadAll(response.Body)          // Membaca body response dari response yang telah kita dapatkan. Ini akan mengembalikan byte slice yang berisi isi body response.
	assert.Equal(t, "Hello World!", string(body)) // Mengecek apakah body response sesuai dengan yang kita harapkan, yaitu "Hello World!". Jika tidak sesuai, test akan gagal.
	assert.Equal(t, 200, response.StatusCode)
	/*
		Ringkasan Alur
		Buat router dan handler.
		Buat request palsu.
		Rekam respons handler ke ResponseRecorder.
		Cek isi respons menggunakan assert.
	*/
}

func TestProductsParams(t *testing.T) {
	router := httprouter.New()
	router.GET("/products/:id", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Product " + p.ByName("id")
		fmt.Fprint(w, text)
	})
	request := httptest.NewRequest("GET", "http://localhost:8080/products/1", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	response := recorder.Result()
	bytes, _ := io.ReadAll(response.Body)
	assert.Equal(t, "Product 1", string(bytes))
}

func TestProductsNamesParameters(t *testing.T) {
	router := httprouter.New()
	router.GET("/products/:id/items/:itemId", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Product " + p.ByName("id") + " item " + p.ByName("itemId")
		fmt.Fprint(w, text)
	})
	resquest := httptest.NewRequest("GET", "http://localhost:8080/products/1/items/2", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, resquest)
	response := recorder.Result()
	bytes, _ := io.ReadAll(response.Body)
	assert.Equal(t, "Product 1 item 2", string(bytes))
}

func TestProductsCatchAllParameters(t *testing.T) {
	router := httprouter.New()
	router.GET("/images/*image", func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		text := "Image : " + p.ByName("image")
		fmt.Fprint(w, text)
	})
	request := httptest.NewRequest("GET", "http://localhost:8080/images/small/profile.png", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	bytes, _ := io.ReadAll(recorder.Body)
	assert.Equal(t, "Image : /small/profile.png", string(bytes))
}
