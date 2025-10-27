package api

import (
	"belajargolangapibook/db"
	"belajargolangapibook/models"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

func GetAllBooks(c echo.Context) error {
	db, err := db.ConnectDB()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil koneksi database"})
	}
	db.Close()
	// Mengambil daftar semua buku dari database
	books, err := models.GetAllBooks(db)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil daftar buku"})
	}
	return c.JSON(http.StatusOK, books)
}
func GetBookByID(c echo.Context) error {
	db, err := db.ConnectDB()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil koneksi database"})
	}
	defer db.Close()
	// Mengambil ID buku dari parameter URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "ID buku tidak valid"})
	}
	// Mengambil buku dari database berdasarkan ID
	book, err := models.GetBookByID(db, id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "Buku tidak ditemukan"})
	}
	return c.JSON(http.StatusOK, book)
}

// CreateBook membuat buku baru
func CreateBook(c echo.Context) error {
	// Mengambil koneksi database
	db, err := db.ConnectDB()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil koneksi database"})
	}
	defer db.Close()
	// Membaca data buku dari request body
	var book models.Books
	if err := c.Bind(&book); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Data buku tidak valid"})
	}
	// Menambahkan buku baru ke database
	err = models.CreateBook(db, &book)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menambahkan buku"})
	}
	return c.JSON(http.StatusCreated, book)
}

// UpdateBook memperbarui informasi buku
func UpdateBook(c echo.Context) error {
	// Mengambil koneksi database
	db, err := db.ConnectDB()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil koneksi database"})
	}
	defer db.Close()
	// Mengambil ID buku dari parameter URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "ID buku tidak valid"})
	}
	// Binding data buku dari request body
	var book models.Books
	if err := c.Bind(&book); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "Data buku tidak valid"})
	}
	// Memperbarui informasi buku dalam database
	err = models.UpdateBook(db, id, &book)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal memperbarui buku"})
	}
	return c.JSON(http.StatusOK, book)
}

// DeleteBook menghapus buku
func DeleteBook(c echo.Context) error {
	// Mengambil koneksi database
	db, err := db.ConnectDB()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal mengambil koneksi database"})
	}
	defer db.Close()
	// Mengambil ID buku dari parameter URL
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "ID buku tidak valid"})
	}
	// Menghapus buku dari database
	err = models.DeleteBook(db, id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": "Gagal menghapus buku"})
	}
	return c.JSON(http.StatusOK, map[string]string{"message": "Buku berhasil dihapus"})
}
