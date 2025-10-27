package models

import "database/sql"

type Books struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Publisher   string `json:"publisher"`
	PublishYear int    `json:"publish_year"`
}

func GetAllBooks(db *sql.DB) ([]Books, error) {
	rows, err := db.Query("SELECT id, title, category, publisher, publish_year FROM books")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []Books
	for rows.Next() {
		var book Books
		if err := rows.Scan(&book.ID, &book.Title, &book.Category, &book.Publisher, &book.PublishYear); err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return books, nil
}

func GetBookByID(db *sql.DB, id int) (*Books, error) {
	var book Books
	err := db.QueryRow("SELECT id, title, category, publisher, publish_year FROM books WHERE id = ?", id).Scan(&book.ID, &book.Title, &book.Category, &book.Publisher, &book.PublishYear)
	if err != nil {
		return &book, err
	}
	return &book, nil
}

func CreateBook(db *sql.DB, book *Books) error {
	_, err := db.Exec("INSERT INTO book (id,title, category, publisher, publish_year) VALUES (?,?, ?, ?, ?)", book.ID, book.Title, book.Category, book.Publisher, book.PublishYear)
	if err != nil {
		return err
	}
	return nil
}

func UpdateBook(db *sql.DB, id int, book *Books) error {
	_, err := db.Exec("UPDATE books SET title = ?, category = ?, publisher = ?, publish_year = ? WHERE id = ?",
		book.Title, book.Category, book.Publisher, book.PublishYear, id)
	if err != nil {
		return err
	}
	return nil
}

func DeleteBook(db *sql.DB, id int) error {
	_, err := db.Exec("DELETE FROM books WHERE id = ?", id)
	if err != nil {
		return err
	}
	return nil
}
