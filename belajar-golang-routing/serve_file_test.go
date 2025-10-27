package main

import (
	"embed"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/julienschmidt/httprouter"
	"github.com/stretchr/testify/assert"
)

//go:embed resources
var resources embed.FS

func TestServeFile(t *testing.T) {
	router := httprouter.New()
	directory, _ := fs.Sub(resources, "resources")           // Menggunakan fs.Sub untuk membuat file system baru yang hanya berisi direktori "resources". Ini akan mengembalikan object fs.FS yang berisi file system yang telah kita buat.
	router.ServeFiles("/file/*filepath", http.FS(directory)) // staticFiles adalah variabel yang berisi file system yang telah kita buat sebelumnya
	request := httptest.NewRequest("GET", "http://localhost:8080/file/hello.txt", nil)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)           // Menjalankan handler yang telah kita buat dengan request dan recorder. Ini akan mengeksekusi handler untuk route "/file/*filepath" dan menyimpan hasilnya di recorder.
	response := recorder.Result()                 // Mengambil hasil response dari recorder. Ini adalah object http.Response yang berisi status code, header, dan body response.
	body, _ := io.ReadAll(response.Body)          // Membaca body response dari response yang telah kita dapatkan. Ini akan mengembalikan byte slice yang berisi isi body response.
	assert.Equal(t, "Hello Wordl!", string(body)) // Mengecek apakah body response sesuai dengan yang kita harapkan, yaitu "Hello World!". Jika tidak sesuai, test akan gagal.
}
